package cli

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/urfave/cli/v3"

	"github.com/bmorton/smobotctl"
	"github.com/bmorton/smobotctl/internal/cooklog"
	"github.com/bmorton/smobotctl/internal/smobot"
)

// mcpInstructions is what the server tells a client's model about itself.
const mcpInstructions = `Tools for a Smobot kamado/BBQ temperature controller on the local network, ` +
	`plus cooking reference material.

- Before advising on temperatures, timing, or fire setup, call read_guide (start with skill "bbq-cooking"). ` +
	`Do not answer cooking numbers from memory when a guide covers the cut.
- Readings are in the unit the device is set to, which cannot be detected: every result has a "units" field ` +
	`("f" or "c") stating what was assumed. A null reading means "not reported", never zero.
- The device is slow and handles one request at a time. Do not call device tools in parallel, ` +
	`and do not poll faster than every 30 seconds.
- set_setpoint changes a live fire. Call it only when the user asked for that temperature. ` +
	`It works only while state is "active"; a cook cannot be started or stopped remotely.`

func mcpCommand(build Build) *cli.Command {
	return &cli.Command{
		Name:  "mcp",
		Usage: "serve the device and the cooking guides to an AI agent over MCP (stdio)",
		Description: "Runs a Model Context Protocol server on stdin/stdout, for agents that use\n" +
			"MCP tools instead of a shell. It offers the same operations as the CLI\n" +
			"(status, set_setpoint, wifi, discover, list_devices, cook_summary) and\n" +
			"the embedded skills as tools (list_guides, read_guide) and resources.\n\n" +
			"   claude mcp add smobot -- smobotctl mcp\n" +
			"   claude mcp add smobot -- smobotctl --host 192.168.1.50 mcp\n\n" +
			"The global flags and config file choose the default device; each tool\n" +
			"also takes a host or device argument. There is no blocking wait tool:\n" +
			"agents should poll status no faster than every 30 seconds.",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			server, err := newMCPServer(build, selectionFrom(cmd))
			if err != nil {
				return err
			}
			err = server.Run(ctx, &mcp.StdioTransport{})
			if ctx.Err() != nil {
				return nil
			}
			return err
		},
	}
}

// Short names for the handler signature the SDK wants.
type (
	toolReq = *mcp.CallToolRequest
	toolRes = *mcp.CallToolResult
)

// deviceArgs are the arguments every device tool takes.
type deviceArgs struct {
	Host   string `json:"host,omitempty" jsonschema:"IP or hostname of the Smobot; omit to use the default device"`
	Device string `json:"device,omitempty" jsonschema:"name of a saved device (see list_devices); omit to use the default"`
}

// mcpTools implements the tools against a default device selection.
type mcpTools struct {
	defaults selection
}

// target resolves the device a tool call refers to.
func (m *mcpTools) target(args deviceArgs) (*target, error) {
	sel := m.defaults
	if args.Host != "" {
		sel.host, sel.device = args.Host, ""
	}
	if args.Device != "" {
		sel.host, sel.device = "", args.Device
	}
	return sel.target()
}

// toolError renders an error the way the CLI's JSON errors read, so an agent
// gets the same code and hint either way.
func toolError(ctx context.Context, err error) error {
	ce := classify(ctx, err)
	msg := fmt.Sprintf("%s: %s", ce.code, ce.Error())
	if ce.hint != "" {
		msg += " (hint: " + strings.ReplaceAll(ce.hint, "--force", "the CLI's --force") + ")"
	}
	return errors.New(msg)
}

func newMCPServer(build Build, defaults selection) (*mcp.Server, error) {
	server := mcp.NewServer(
		&mcp.Implementation{Name: "smobotctl", Title: "Smobot grill controller", Version: build.Version},
		&mcp.ServerOptions{Instructions: mcpInstructions},
	)
	m := &mcpTools{defaults: defaults}
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}

	mcp.AddTool(server, &mcp.Tool{
		Name:  "status",
		Title: "Read the grill",
		Description: "Read the Smobot once: controller state (active or inactive), grill temperature, setpoint, " +
			"both food probes, damper position, and lid. Unreported readings are null.",
		Annotations: readOnly,
	}, m.status)

	mcp.AddTool(server, &mcp.Tool{
		Name:  "set_setpoint",
		Title: "Change the grill setpoint",
		Description: "Change the grill's target temperature on a live fire, then read it back to confirm. " +
			"Only works while the controller is active. Use a multiple of 5 within 100-800°F (38-427°C). " +
			"The result's verified field is the proof it took. Set dry_run to check without sending.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false), IdempotentHint: true},
	}, m.setSetpoint)

	mcp.AddTool(server, &mcp.Tool{
		Name:  "wifi",
		Title: "Check the device's Wi-Fi",
		Description: "The Wi-Fi network the Smobot is on and its signal strength in dBm, from its last scan. " +
			"Below about -75 dBm explains slow or failed requests.",
		Annotations: readOnly,
	}, m.wifi)

	mcp.AddTool(server, &mcp.Tool{
		Name:  "discover",
		Title: "Find Smobots on the network",
		Description: "Scan the local network (or the given subnets) for Smobots. Takes up to a minute. " +
			"An empty list is a normal result; try the subnet the device is on.",
		Annotations: readOnly,
	}, m.discover)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_devices",
		Title:       "List saved devices",
		Description: "The devices saved in smobotctl's config file, which one is the default, and their units.",
		Annotations: readOnly,
	}, m.listDevices)

	mcp.AddTool(server, &mcp.Tool{
		Name:  "cook_summary",
		Title: "Summarize a cook log",
		Description: "Summarize a cook from a log written by `smobotctl watch --log <file>`: duration, how well " +
			"the pit held its setpoint, each food probe's rate of rise, and a straight-line ETA to a target. " +
			"The ETA is unreliable before and during the stall; present it as a rough guide.",
		Annotations: readOnly,
	}, m.cookSummary)

	mcp.AddTool(server, &mcp.Tool{
		Name:  "list_guides",
		Title: "List the cooking and usage guides",
		Description: "List the guides this server carries and their files: bbq-cooking (temperatures, timing, " +
			"techniques, and grill setup for every common meat) and smobotctl (how the controller behaves).",
		Annotations: readOnly,
	}, m.listGuides)

	mcp.AddTool(server, &mcp.Tool{
		Name:  "read_guide",
		Title: "Read a guide",
		Description: "Read a guide file as Markdown. With no arguments, returns the bbq-cooking overview, which " +
			"says which reference file covers what (e.g. references/beef.md, references/temperatures.md, " +
			"references/grills/big-green-egg.md). Read the relevant reference before giving cooking advice.",
		Annotations: readOnly,
	}, m.readGuide)

	all, err := skills()
	if err != nil {
		return nil, err
	}
	for _, skill := range all {
		for _, file := range skill.Files {
			server.AddResource(&mcp.Resource{
				URI:         guideURI(skill.Name, file),
				Name:        skill.Name + "/" + file,
				Description: guideDescription(skill, file),
				MIMEType:    "text/markdown",
			}, readGuideResource)
		}
	}
	return server, nil
}

func (m *mcpTools) status(ctx context.Context, _ toolReq, args deviceArgs) (toolRes, *smobot.Status, error) {
	t, err := m.target(args)
	if err != nil {
		return nil, nil, toolError(ctx, err)
	}
	st, err := t.status(ctx)
	if err != nil {
		return nil, nil, toolError(ctx, err)
	}
	return nil, st, nil
}

type setSetpointArgs struct {
	deviceArgs
	Temperature string `json:"temperature" jsonschema:"target grill temperature: a number in the device's unit, or with an f or c suffix to convert (225, 225f, 107c)"`
	DryRun      bool   `json:"dry_run,omitempty" jsonschema:"validate and report what would change without sending it"`
}

func (m *mcpTools) setSetpoint(ctx context.Context, _ toolReq, args setSetpointArgs) (toolRes, *setpointResult, error) {
	t, err := m.target(args.deviceArgs)
	if err != nil {
		return nil, nil, toolError(ctx, err)
	}
	res, err := t.changeSetpoint(ctx, args.Temperature, setpointOptions{dryRun: args.DryRun})
	if err != nil {
		return nil, nil, toolError(ctx, err)
	}
	return nil, res, nil
}

func (m *mcpTools) wifi(ctx context.Context, _ toolReq, args deviceArgs) (toolRes, *smobot.Network, error) {
	t, err := m.target(args)
	if err != nil {
		return nil, nil, toolError(ctx, err)
	}
	n, err := t.Network(ctx)
	if err != nil {
		return nil, nil, toolError(ctx, err)
	}
	return nil, n, nil
}

type discoverArgs struct {
	Subnets []string `json:"subnets,omitempty" jsonschema:"IPv4 CIDRs to scan, e.g. 192.168.1.0/24; omit to scan this machine's own networks"`
}

type discoverResult struct {
	Scanned []string     `json:"scanned"`
	Devices []discovered `json:"devices"`
}

func (m *mcpTools) discover(ctx context.Context, _ toolReq, args discoverArgs) (toolRes, *discoverResult, error) {
	prefixes, err := scanPrefixes(args.Subnets)
	if err != nil {
		return nil, nil, toolError(ctx, err)
	}
	res := &discoverResult{}
	var hosts []string
	for _, p := range prefixes {
		res.Scanned = append(res.Scanned, p.String())
		hosts = append(hosts, prefixHosts(p)...)
	}
	u := parseUnitsOr(m.defaults.units, fahrenheit)
	res.Devices = probeAll(ctx, hosts, 1500*time.Millisecond, m.defaults.timeout, u)
	return nil, res, nil
}

func (m *mcpTools) listDevices(ctx context.Context, _ toolReq, _ struct{}) (toolRes, *configView, error) {
	cfg, file, err := loadConfigAt(m.defaults.config)
	if err != nil {
		return nil, nil, toolError(ctx, err)
	}
	view := viewOf(cfg, file)
	return nil, &view, nil
}

type cookSummaryArgs struct {
	LogFile     string `json:"log_file" jsonschema:"path to an NDJSON log written by smobotctl watch --log"`
	Food1Target string `json:"food1_target,omitempty" jsonschema:"estimate when food probe 1 reaches this temperature, e.g. 203"`
	Food2Target string `json:"food2_target,omitempty" jsonschema:"estimate when food probe 2 reaches this temperature"`
}

func (m *mcpTools) cookSummary(
	ctx context.Context, _ toolReq, args cookSummaryArgs,
) (toolRes, *cooklog.Summary, error) {
	f, err := os.Open(args.LogFile)
	if err != nil {
		return nil, nil, toolError(ctx, usageErrorf("%v", err))
	}
	defer func() { _ = f.Close() }()
	readings, skipped, err := cooklog.Read(f)
	if err != nil {
		return nil, nil, toolError(ctx, err)
	}
	if len(readings) == 0 {
		return nil, nil, toolError(ctx, usageErrorf("%s has no readings", args.LogFile))
	}
	u := parseUnitsOr(readings[len(readings)-1].Units, fahrenheit)
	opts := cooklog.Options{Window: 30 * time.Minute, Tolerance: 15}
	targets := []struct {
		arg  string
		dest **int
	}{{args.Food1Target, &opts.Food1Target}, {args.Food2Target, &opts.Food2Target}}
	for _, tgt := range targets {
		if tgt.arg == "" {
			continue
		}
		v, err := parseTemp(tgt.arg, u)
		if err != nil {
			return nil, nil, toolError(ctx, usageErrorf("%v", err))
		}
		*tgt.dest = &v
	}
	s, err := cooklog.Summarize(readings, opts)
	if err != nil {
		return nil, nil, toolError(ctx, usageErrorf("%v", err))
	}
	s.Skipped = skipped
	return nil, s, nil
}

type guidesResult struct {
	Guides []skillInfo `json:"guides"`
}

func (m *mcpTools) listGuides(ctx context.Context, _ toolReq, _ struct{}) (toolRes, *guidesResult, error) {
	all, err := skills()
	if err != nil {
		return nil, nil, toolError(ctx, err)
	}
	return nil, &guidesResult{Guides: all}, nil
}

type readGuideArgs struct {
	Skill string `json:"skill,omitempty" jsonschema:"which guide: bbq-cooking (default) or smobotctl"`
	File  string `json:"file,omitempty" jsonschema:"file within the guide, e.g. references/pork.md; default SKILL.md, the overview"`
}

// readGuide returns Markdown as plain text content; a JSON wrapper would only
// make it harder to read.
func (m *mcpTools) readGuide(ctx context.Context, _ toolReq, args readGuideArgs) (toolRes, any, error) {
	name := args.Skill
	if name == "" {
		name = "bbq-cooking"
	}
	text, err := guideText(name, args.File)
	if err != nil {
		return nil, nil, toolError(ctx, err)
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil, nil
}

// guideText reads one file of an embedded skill.
func guideText(skillName, file string) (string, error) {
	skill, err := findSkill(skillName)
	if err != nil {
		return "", err
	}
	if file == "" {
		file = "SKILL.md"
	}
	data, err := fs.ReadFile(smobotctl.Skills, path.Join("skills", skill.Name, path.Clean(file)))
	if err != nil {
		return "", usageErrorf("guide %q has no file %q (have: %s)", skill.Name, file, strings.Join(skill.Files, ", "))
	}
	return string(data), nil
}

const guideScheme = "smobotctl://guides/"

func guideURI(skill, file string) string { return guideScheme + skill + "/" + file }

func guideDescription(skill skillInfo, file string) string {
	if file == "SKILL.md" {
		return skill.Description
	}
	return fmt.Sprintf("%s reference: %s", skill.Name, strings.TrimSuffix(path.Base(file), ".md"))
}

func readGuideResource(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	uri := req.Params.URI
	skill, file, ok := strings.Cut(strings.TrimPrefix(uri, guideScheme), "/")
	if !ok || !strings.HasPrefix(uri, guideScheme) {
		return nil, mcp.ResourceNotFoundError(uri)
	}
	text, err := guideText(skill, file)
	if err != nil {
		return nil, mcp.ResourceNotFoundError(uri)
	}
	return &mcp.ReadResourceResult{
		Contents: []*mcp.ResourceContents{{URI: uri, MIMEType: "text/markdown", Text: text}},
	}, nil
}
