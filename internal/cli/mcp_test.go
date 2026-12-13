package cli

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bmorton/smobotctl/internal/smobottest"
)

// connectMCP starts the MCP server against a default host and returns a
// connected client session.
func connectMCP(t *testing.T, host string) *mcp.ClientSession {
	t.Helper()
	sel := selection{host: host, config: filepath.Join(t.TempDir(), "config.yaml"), timeout: 5 * time.Second}
	server, err := newMCPServer(Build{Version: "test"}, sel)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	serverSide, clientSide := mcp.NewInMemoryTransports()
	if _, err := server.Connect(ctx, serverSide, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(ctx, clientSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

// call invokes a tool and returns its structured result and text.
func call(t *testing.T, s *mcp.ClientSession, tool string, args map[string]any) (map[string]any, string, bool) {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", tool, err)
	}
	var text strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			text.WriteString(tc.Text)
		}
	}
	var structured map[string]any
	if res.StructuredContent != nil {
		raw, _ := json.Marshal(res.StructuredContent)
		_ = json.Unmarshal(raw, &structured)
	}
	return structured, text.String(), res.IsError
}

func TestMCPTools(t *testing.T) {
	dev := smobottest.New(t)
	s := connectMCP(t, dev.Host())

	tools, err := s.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
		if tool.Description == "" {
			t.Errorf("tool %s has no description", tool.Name)
		}
	}
	slices.Sort(names)
	want := []string{
		"cook_summary", "discover", "list_devices", "list_guides", "read_guide", "set_setpoint", "status", "wifi",
	}
	if !slices.Equal(names, want) {
		t.Fatalf("tools = %v, want %v", names, want)
	}

	status, _, isErr := call(t, s, "status", nil)
	if isErr || status["state"] != "active" || status["grill_temp"] != 229.0 || status["units"] != "f" {
		t.Errorf("status = %v (error %v)", status, isErr)
	}
	if v, ok := status["food2_temp"]; !ok || v != nil {
		t.Errorf("food2_temp = %v (present %v), want an explicit null", v, ok)
	}

	wifi, _, isErr := call(t, s, "wifi", nil)
	if isErr || wifi["ssid"] != "backyard" || wifi["signal_dbm"] != -61.0 {
		t.Errorf("wifi = %v (error %v)", wifi, isErr)
	}
}

func TestMCPSetSetpoint(t *testing.T) {
	dev := smobottest.New(t)
	s := connectMCP(t, dev.Host())

	res, _, isErr := call(t, s, "set_setpoint", map[string]any{"temperature": "275", "dry_run": true})
	if isErr || res["dry_run"] != true || res["sent"] != false || dev.Setpoint() != 250 {
		t.Errorf("dry run = %v (error %v), device at %v", res, isErr, dev.Setpoint())
	}
	res, _, isErr = call(t, s, "set_setpoint", map[string]any{"temperature": "135c"})
	if isErr || res["verified"] != true || res["setpoint"] != 275.0 || dev.Setpoint() != 275 {
		t.Errorf("set = %v (error %v), device at %v", res, isErr, dev.Setpoint())
	}

	// Failures come back as tool errors carrying the CLI's error code.
	_, text, isErr := call(t, s, "set_setpoint", map[string]any{"temperature": "2000"})
	if !isErr || !strings.HasPrefix(text, "usage:") {
		t.Errorf("out-of-range setpoint: error %v, %q", isErr, text)
	}
	dev.Replace(smobottest.InactivePayload())
	before := len(dev.Requests())
	_, text, isErr = call(t, s, "set_setpoint", map[string]any{"temperature": "250"})
	if !isErr || !strings.HasPrefix(text, "inactive:") {
		t.Errorf("inactive setpoint: error %v, %q", isErr, text)
	}
	if slices.Contains(dev.Requests()[before:], "POST /ajax/setgrillset") {
		t.Error("a setpoint was sent to an inactive controller")
	}
}

func TestMCPDeviceArgument(t *testing.T) {
	dev := smobottest.New(t)
	other := smobottest.New(t)
	other.Set("grl", 301)
	s := connectMCP(t, dev.Host())

	status, _, isErr := call(t, s, "status", map[string]any{"host": other.Host()})
	if isErr || status["grill_temp"] != 301.0 {
		t.Errorf("status with a host argument = %v (error %v), want the other device", status, isErr)
	}
	_, text, isErr := call(t, s, "status", map[string]any{"device": "nope"})
	if !isErr || !strings.HasPrefix(text, "no_device:") {
		t.Errorf("unknown device: error %v, %q", isErr, text)
	}
}

func TestMCPGuides(t *testing.T) {
	s := connectMCP(t, "192.0.2.1")
	ctx := context.Background()

	_, text, isErr := call(t, s, "read_guide", nil)
	if isErr || !strings.Contains(text, "name: bbq-cooking") {
		t.Errorf("read_guide default: error %v, %.60q", isErr, text)
	}
	_, text, isErr = call(t, s, "read_guide", map[string]any{"file": "references/temperatures.md"})
	if isErr || !strings.Contains(text, "165°F") {
		t.Errorf("read_guide temperatures: error %v, %.60q", isErr, text)
	}
	if _, _, isErr := call(t, s, "read_guide", map[string]any{"file": "../../go.mod"}); !isErr {
		t.Error("read_guide escaped the guide directory")
	}
	guides, _, _ := call(t, s, "list_guides", nil)
	if list, _ := guides["guides"].([]any); len(list) != 2 {
		t.Errorf("list_guides = %v", guides)
	}

	resources, err := s.ListResources(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	uri := "smobotctl://guides/bbq-cooking/references/beef.md"
	if !slices.ContainsFunc(resources.Resources, func(r *mcp.Resource) bool { return r.URI == uri }) {
		t.Fatalf("resources do not include %s", uri)
	}
	read, err := s.ReadResource(ctx, &mcp.ReadResourceParams{URI: uri})
	if err != nil || len(read.Contents) != 1 || !strings.Contains(read.Contents[0].Text, "Brisket") {
		t.Errorf("ReadResource(%s) = %v, %v", uri, read, err)
	}
}
