package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bmorton/smobotctl"
	"github.com/bmorton/smobotctl/internal/smobottest"
)

type result struct {
	stdout, stderr string
	code           int
}

// run executes the CLI with an isolated config file and environment.
func run(t *testing.T, cfgPath string, args ...string) result {
	t.Helper()
	ambient := []string{"SMOBOT_HOST", "SMOBOT_DEVICE", "SMOBOTCTL_OUTPUT", "SMOBOTCTL_UNITS", "SMOBOTCTL_TIMEOUT"}
	for _, env := range ambient {
		t.Setenv(env, "")
		_ = os.Unsetenv(env)
	}
	t.Setenv("SMOBOTCTL_CONFIG", cfgPath)
	var stdout, stderr bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	code := Run(ctx, append([]string{"smobotctl"}, args...), &stdout, &stderr, Build{Version: "test"})
	return result{stdout.String(), stderr.String(), code}
}

func tempConfig(t *testing.T) string {
	return filepath.Join(t.TempDir(), "smobotctl", "config.yaml")
}

func decode(t *testing.T, s string) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("output is not a JSON object: %v\n%s", err, s)
	}
	return v
}

func TestStatusText(t *testing.T) {
	dev := smobottest.New(t)
	res := run(t, tempConfig(t), "--host", dev.Host(), "status")
	if res.code != ExitOK {
		t.Fatalf("exit %d: %s", res.code, res.stderr)
	}
	for _, want := range []string{"(active)", "229°F", "250°F", "203°F", "52%", "closed", "01:23:45"} {
		if !strings.Contains(res.stdout, want) {
			t.Errorf("status output lacks %q:\n%s", want, res.stdout)
		}
	}
}

// The device reports bare numbers in its own unit: --units relabels them and
// must not convert them.
func TestStatusUnitsLabelOnly(t *testing.T) {
	dev := smobottest.New(t)
	res := run(t, tempConfig(t), "--host", dev.Host(), "--units", "c", "status")
	if !strings.Contains(res.stdout, "250°C") {
		t.Errorf("status should label the raw setpoint as Celsius:\n%s", res.stdout)
	}
	res = run(t, tempConfig(t), "--host", dev.Host(), "--units", "c", "-o", "json", "status")
	if got := decode(t, res.stdout); got["units"] != "c" || got["setpoint"] != 250.0 {
		t.Errorf("unexpected JSON: %s", res.stdout)
	}
}

func TestStatusInactive(t *testing.T) {
	dev := smobottest.New(t)
	dev.Replace(smobottest.InactivePayload())
	res := run(t, tempConfig(t), "--host", dev.Host(), "-o", "json", "status")
	got := decode(t, res.stdout)
	if got["state"] != "inactive" || got["lid_open"] != nil || got["damper_percent"] != nil {
		t.Errorf("unexpected inactive status: %s", res.stdout)
	}
}

func TestStatusJSON(t *testing.T) {
	dev := smobottest.New(t)
	// Global flags are accepted after the subcommand too.
	res := run(t, tempConfig(t), "status", "--host", dev.Host(), "-o", "json")
	if res.code != ExitOK {
		t.Fatalf("exit %d: %s", res.code, res.stderr)
	}
	got := decode(t, res.stdout)
	if got["state"] != "active" || got["units"] != "f" || got["grill_temp"] != 229.0 || got["setpoint"] != 250.0 {
		t.Errorf("unexpected status: %s", res.stdout)
	}
	if v, ok := got["food2_temp"]; !ok || v != nil {
		t.Errorf("food2_temp = %v (present %v), want an explicit null", v, ok)
	}
}

func TestNoDevice(t *testing.T) {
	res := run(t, tempConfig(t), "status")
	if res.code != ExitNoDevice {
		t.Errorf("exit %d, want %d", res.code, ExitNoDevice)
	}
	if !strings.Contains(res.stderr, "no device selected") || !strings.Contains(res.stderr, "hint:") {
		t.Errorf("stderr should explain and hint:\n%s", res.stderr)
	}
}

func TestUnreachableJSONError(t *testing.T) {
	dev := smobottest.New(t)
	host := dev.Host()
	dev.Close()
	res := run(t, tempConfig(t), "-o", "json", "--host", host, "--timeout", "1s", "status")
	if res.code != ExitUnreachable {
		t.Fatalf("exit %d, want %d: %s", res.code, ExitUnreachable, res.stderr)
	}
	if res.stdout != "" {
		t.Errorf("stdout should be empty on failure, got %q", res.stdout)
	}
	errObj, _ := decode(t, res.stderr)["error"].(map[string]any)
	if errObj["code"] != "unreachable" {
		t.Errorf("error code = %v, want unreachable: %s", errObj["code"], res.stderr)
	}
}

func TestUsageError(t *testing.T) {
	res := run(t, tempConfig(t), "status", "--no-such-flag")
	if res.code != ExitUsage {
		t.Errorf("exit %d, want %d: %s", res.code, ExitUsage, res.stderr)
	}
	res = run(t, tempConfig(t), "-o", "yaml", "status")
	if res.code != ExitUsage {
		t.Errorf("exit %d for a bad --output, want %d: %s", res.code, ExitUsage, res.stderr)
	}
}

func TestSetpointSet(t *testing.T) {
	dev := smobottest.New(t)
	res := run(t, tempConfig(t), "--host", dev.Host(), "-o", "json", "setpoint", "set", "275")
	if res.code != ExitOK {
		t.Fatalf("exit %d: %s", res.code, res.stderr)
	}
	got := decode(t, res.stdout)
	if got["previous"] != 250.0 || got["setpoint"] != 275.0 || got["verified"] != true || got["units"] != "f" {
		t.Errorf("unexpected result: %s", res.stdout)
	}
	if dev.Setpoint() != 275 {
		t.Errorf("device setpoint = %v, want 275", dev.Setpoint())
	}
}

func TestSetpointCelsiusArgument(t *testing.T) {
	dev := smobottest.New(t)
	res := run(t, tempConfig(t), "--host", dev.Host(), "setpoint", "set", "107c")
	if res.code != ExitOK {
		t.Fatalf("exit %d: %s", res.code, res.stderr)
	}
	if dev.Setpoint() != 225 {
		t.Errorf("device setpoint = %v, want 225 (107°C)", dev.Setpoint())
	}
	if !strings.Contains(res.stdout, "250°F -> 225°F (confirmed)") {
		t.Errorf("unexpected output: %s", res.stdout)
	}
	// On a Celsius device a bare number is Celsius and an f suffix converts.
	res = run(t, tempConfig(t), "--host", dev.Host(), "--units", "c", "setpoint", "set", "230f")
	if res.code != ExitOK || dev.Setpoint() != 110 {
		t.Errorf("230f on a Celsius device: exit %d, setpoint %v, want 110: %s", res.code, dev.Setpoint(), res.stderr)
	}
}

func TestSetpointGuards(t *testing.T) {
	dev := smobottest.New(t)
	posted := func() bool { return slices.Contains(dev.Requests(), "POST /ajax/setgrillset") }

	res := run(t, tempConfig(t), "--host", dev.Host(), "setpoint", "set", "2250")
	if res.code != ExitUsage || posted() {
		t.Errorf("out-of-range setpoint: exit %d, posted %v; want exit %d and no write", res.code, posted(), ExitUsage)
	}
	res = run(t, tempConfig(t), "--host", dev.Host(), "setpoint", "set", "hot")
	if res.code != ExitUsage || posted() {
		t.Errorf("non-numeric setpoint: exit %d, posted %v; want exit %d and no write", res.code, posted(), ExitUsage)
	}
	res = run(t, tempConfig(t), "--host", dev.Host(), "setpoint", "set", "--dry-run", "300")
	if res.code != ExitOK || posted() || !strings.Contains(res.stdout, "would set") {
		t.Errorf("dry run: exit %d, posted %v, output %q", res.code, posted(), res.stdout)
	}
	if dev.Setpoint() != 250 {
		t.Errorf("device setpoint changed to %v", dev.Setpoint())
	}
}

// The device says OK and then rounds the value; that must not pass as success.
func TestSetpointCoerced(t *testing.T) {
	dev := smobottest.New(t)
	res := run(t, tempConfig(t), "--host", dev.Host(), "setpoint", "set", "303")
	if res.code != ExitRejected {
		t.Fatalf("exit %d, want %d: %s", res.code, ExitRejected, res.stderr)
	}
	if !strings.Contains(res.stderr, "device reports 300°F") {
		t.Errorf("stderr should say what the device reports:\n%s", res.stderr)
	}
}

func TestSetpointInactive(t *testing.T) {
	dev := smobottest.New(t)
	dev.Replace(smobottest.InactivePayload())
	res := run(t, tempConfig(t), "--host", dev.Host(), "-o", "json", "setpoint", "set", "250")
	if res.code != ExitRejected || slices.Contains(dev.Requests(), "POST /ajax/setgrillset") {
		t.Fatalf("exit %d, requests %v; want exit %d and no write", res.code, dev.Requests(), ExitRejected)
	}
	errObj, _ := decode(t, res.stderr)["error"].(map[string]any)
	if errObj["code"] != "inactive" {
		t.Errorf("error code = %v, want inactive", errObj["code"])
	}
	// --force sends it; the device ignores it, which read-back catches.
	res = run(t, tempConfig(t), "--host", dev.Host(), "setpoint", "set", "--force", "250")
	if res.code != ExitRejected || !slices.Contains(dev.Requests(), "POST /ajax/setgrillset") {
		t.Errorf("forced: exit %d, requests %v", res.code, dev.Requests())
	}
}

func TestConfigDevices(t *testing.T) {
	dev := smobottest.New(t)
	cfg := tempConfig(t)

	if res := run(t, cfg, "config", "add", "patio", dev.Host()); res.code != ExitOK {
		t.Fatalf("config add: exit %d: %s", res.code, res.stderr)
	}
	if res := run(t, cfg, "config", "add", "garage", "192.0.2.10"); res.code != ExitOK {
		t.Fatalf("config add: exit %d: %s", res.code, res.stderr)
	}
	// The first device saved is the default.
	if res := run(t, cfg, "setpoint", "get"); res.code != ExitOK || strings.TrimSpace(res.stdout) != "250°F" {
		t.Errorf("setpoint get via default device: exit %d, %q, %s", res.code, res.stdout, res.stderr)
	}
	if res := run(t, cfg, "--device", "patio", "status"); res.code != ExitOK {
		t.Errorf("status --device patio: exit %d: %s", res.code, res.stderr)
	}
	if res := run(t, cfg, "--device", "nope", "status"); res.code != ExitNoDevice {
		t.Errorf("status --device nope: exit %d, want %d", res.code, ExitNoDevice)
	}

	res := run(t, cfg, "-o", "json", "config", "use", "garage")
	if res.code != ExitOK || decode(t, res.stdout)["default"] != "garage" {
		t.Errorf("config use: exit %d, %s %s", res.code, res.stdout, res.stderr)
	}
	res = run(t, cfg, "config", "list")
	if !strings.Contains(res.stdout, "garage  192.0.2.10") || !strings.Contains(res.stdout, "*") {
		t.Errorf("config list:\n%s", res.stdout)
	}
	// Removing the default leaves one device, which is then used implicitly.
	if res := run(t, cfg, "config", "remove", "garage"); res.code != ExitOK {
		t.Fatalf("config remove: exit %d: %s", res.code, res.stderr)
	}
	if res := run(t, cfg, "status"); res.code != ExitOK {
		t.Errorf("status with one remaining device: exit %d: %s", res.code, res.stderr)
	}
	if res := run(t, cfg, "config", "units", "c"); res.code != ExitOK {
		t.Fatalf("config units: exit %d: %s", res.code, res.stderr)
	}
	if res := run(t, cfg, "setpoint", "get"); strings.TrimSpace(res.stdout) != "250°C" {
		t.Errorf("setpoint get after units c = %q", res.stdout)
	}
	// A unit recorded on the device wins over the config-wide one.
	if res := run(t, cfg, "--units", "f", "config", "add", "patio", dev.Host()); res.code != ExitOK {
		t.Fatalf("config add with units: exit %d: %s", res.code, res.stderr)
	}
	if res := run(t, cfg, "setpoint", "get"); strings.TrimSpace(res.stdout) != "250°F" {
		t.Errorf("setpoint get with a per-device unit = %q", res.stdout)
	}
}

func TestWatchNDJSON(t *testing.T) {
	dev := smobottest.New(t)
	res := run(t, tempConfig(t), "--host", dev.Host(), "-o", "json", "watch", "--interval", "1s", "--count", "2")
	if res.code != ExitOK {
		t.Fatalf("exit %d: %s", res.code, res.stderr)
	}
	lines := strings.Split(strings.TrimSpace(res.stdout), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2:\n%s", len(lines), res.stdout)
	}
	for _, line := range lines {
		if decode(t, line)["grill_temp"] != 229.0 {
			t.Errorf("unexpected reading: %s", line)
		}
	}
}

func TestWatchGivesUp(t *testing.T) {
	dev := smobottest.New(t)
	host := dev.Host()
	dev.Close()
	res := run(t, tempConfig(t), "--host", host, "--timeout", "1s", "watch", "--interval", "1s", "--max-failures", "2")
	if res.code != ExitUnreachable {
		t.Errorf("exit %d, want %d: %s", res.code, ExitUnreachable, res.stderr)
	}
}

func TestRaw(t *testing.T) {
	dev := smobottest.New(t)
	res := run(t, tempConfig(t), "--host", dev.Host(), "raw")
	if res.code != ExitOK || decode(t, res.stdout)["grl"] != 229.0 {
		t.Errorf("raw: exit %d, %s %s", res.code, res.stdout, res.stderr)
	}
	res = run(t, tempConfig(t), "--host", dev.Host(), "raw", "nothing-here")
	if res.code != ExitRejected {
		t.Errorf("raw on an unknown path: exit %d, want %d", res.code, ExitRejected)
	}
}

func TestProbeAll(t *testing.T) {
	dev := smobottest.New(t)
	gone := smobottest.New(t)
	goneHost := gone.Host()
	gone.Close()

	found := probeAll(context.Background(), []string{goneHost, dev.Host()}, time.Second, time.Second, fahrenheit)
	if len(found) != 1 || found[0].Host != dev.Host() {
		t.Fatalf("probeAll found %+v, want only %s", found, dev.Host())
	}
}

func TestScanPrefixes(t *testing.T) {
	got, err := scanPrefixes([]string{"192.168.7.33/24"})
	if err != nil || len(got) != 1 || got[0] != netip.MustParsePrefix("192.168.7.0/24") {
		t.Errorf("scanPrefixes = %v, %v", got, err)
	}
	if hosts := prefixHosts(got[0]); len(hosts) != 254 || hosts[0] != "192.168.7.1" || hosts[253] != "192.168.7.254" {
		t.Errorf("prefixHosts gave %d hosts (%s..%s)", len(hosts), hosts[0], hosts[len(hosts)-1])
	}
	if hosts := prefixHosts(netip.MustParsePrefix("10.0.0.5/32")); len(hosts) != 1 {
		t.Errorf("a /32 should scan its one address, got %v", hosts)
	}
	for _, bad := range []string{"10.0.0.0/8", "not-a-cidr", "fe80::/64"} {
		if _, err := scanPrefixes([]string{bad}); err == nil {
			t.Errorf("scanPrefixes(%q) succeeded, want an error", bad)
		}
	}
}

func TestParseTemp(t *testing.T) {
	for in, want := range map[string]int{"225": 225, "225f": 225, "225F": 225, "107c": 225, "107 °C": 225, "120.5c": 249} {
		got, err := parseTemp(in, fahrenheit)
		if err != nil || got != want {
			t.Errorf("parseTemp(%q, f) = %d, %v; want %d", in, got, err, want)
		}
	}
	for in, want := range map[string]int{"107": 107, "107c": 107, "225f": 107} {
		got, err := parseTemp(in, celsius)
		if err != nil || got != want {
			t.Errorf("parseTemp(%q, c) = %d, %v; want %d", in, got, err, want)
		}
	}
}

func TestSkills(t *testing.T) {
	cfg := tempConfig(t)
	res := run(t, cfg, "skill", "show")
	if res.code != ExitOK || !strings.Contains(res.stdout, "name: smobotctl") {
		t.Errorf("skill show: exit %d, %.80q", res.code, res.stdout)
	}
	res = run(t, cfg, "skill", "show", "bbq-cooking", "--file", "references/beef.md")
	if res.code != ExitOK || !strings.Contains(res.stdout, "Brisket") {
		t.Errorf("skill show --file: exit %d, %.80q", res.code, res.stdout)
	}
	if res := run(t, cfg, "skill", "show", "nope"); res.code != ExitUsage {
		t.Errorf("unknown skill: exit %d, want %d", res.code, ExitUsage)
	}
	if res := run(t, cfg, "skill", "show", "bbq-cooking", "--file", "../../go.mod"); res.code != ExitUsage {
		t.Errorf("file outside the skill: exit %d, want %d", res.code, ExitUsage)
	}

	res = run(t, cfg, "-o", "json", "skill", "list")
	if res.code != ExitOK ||
		!strings.Contains(res.stdout, `"bbq-cooking"`) || !strings.Contains(res.stdout, `"smobotctl"`) {
		t.Errorf("skill list: exit %d, %s", res.code, res.stdout)
	}

	dir := t.TempDir()
	if res := run(t, cfg, "skill", "install", "--dir", dir); res.code != ExitOK {
		t.Fatalf("skill install: exit %d: %s", res.code, res.stderr)
	}
	want := []string{"smobotctl/SKILL.md", "bbq-cooking/SKILL.md", "bbq-cooking/references/grills/big-green-egg.md"}
	for _, file := range want {
		if _, err := os.Stat(filepath.Join(dir, file)); err != nil {
			t.Errorf("skill install did not write %s: %v", file, err)
		}
	}
}

// Every relative link in a skill must point at a file that ships with it:
// an agent that follows a dead link has nothing to fall back on.
func TestSkillLinksResolve(t *testing.T) {
	all, err := skills()
	if err != nil {
		t.Fatal(err)
	}
	link := regexp.MustCompile(`\]\(([^)#]+)(#[^)]*)?\)`)
	for _, skill := range all {
		if skill.Description == "" {
			t.Errorf("skill %s has no description in its frontmatter", skill.Name)
		}
		for _, file := range skill.Files {
			data, err := fs.ReadFile(smobotctl.Skills, path.Join("skills", skill.Name, file))
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range link.FindAllStringSubmatch(string(data), -1) {
				target := m[1]
				if strings.Contains(target, "://") {
					continue
				}
				resolved := path.Join(path.Dir(file), target)
				if !slices.Contains(skill.Files, resolved) {
					t.Errorf("%s/%s links to %q, which is not in the skill", skill.Name, file, target)
				}
			}
		}
	}
}

func TestUnknownCommand(t *testing.T) {
	for _, args := range [][]string{{"bogus"}, {"setpoint", "bogus"}, {"config", "bogus"}} {
		if res := run(t, tempConfig(t), args...); res.code != ExitUsage || !strings.Contains(res.stderr, "unknown command") {
			t.Errorf("%v: exit %d, stderr %q; want a usage error", args, res.code, res.stderr)
		}
	}
	if res := run(t, tempConfig(t)); res.code != ExitOK || !strings.Contains(res.stdout, "COMMANDS:") {
		t.Errorf("bare invocation: exit %d, want help", res.code)
	}
	if res := run(t, tempConfig(t), "setpoint"); res.code != ExitOK || !strings.Contains(res.stdout, "get") {
		t.Errorf("bare group: exit %d, %q", res.code, res.stdout)
	}
}

// freePort returns a loopback address nothing is listening on.
func freePort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	return ln.Addr().String()
}

// startSimulator runs `smobotctl simulate` in the background until the test
// ends and returns its address once it is serving.
func startSimulator(t *testing.T, args ...string) string {
	t.Helper()
	addr := freePort(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	go func() {
		all := append([]string{"smobotctl", "simulate", "--listen", addr}, args...)
		done <- Run(ctx, all, io.Discard, io.Discard, Build{})
	}()
	t.Cleanup(func() {
		cancel()
		if code := <-done; code != ExitOK {
			t.Errorf("simulate exited %d", code)
		}
	})
	for range 100 {
		if conn, err := net.Dial("tcp", addr); err == nil {
			_ = conn.Close()
			return addr
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("simulator did not start")
	return ""
}

func TestSimulate(t *testing.T) {
	addr := startSimulator(t, "--food1", "40")
	cfg := tempConfig(t)

	res := run(t, cfg, "--host", addr, "-o", "json", "status")
	got := decode(t, res.stdout)
	if res.code != ExitOK || got["state"] != "active" || got["setpoint"] != 250.0 || got["food2_temp"] != nil {
		t.Fatalf("status against the simulator: exit %d, %s %s", res.code, res.stdout, res.stderr)
	}
	if res := run(t, cfg, "--host", addr, "setpoint", "set", "275"); res.code != ExitOK {
		t.Errorf("setpoint against the simulator: exit %d: %s", res.code, res.stderr)
	}

	idle := startSimulator(t, "--inactive")
	if res := run(t, cfg, "--host", idle, "setpoint", "set", "275"); res.code != ExitRejected {
		t.Errorf("setpoint against an inactive simulator: exit %d, want %d", res.code, ExitRejected)
	}
}

func TestWait(t *testing.T) {
	cfg := tempConfig(t)
	// An hour of cook per second: the pit settles and food 1 warms quickly.
	addr := startSimulator(t, "--speed", "3600", "--food1", "40")

	res := run(t, cfg, "--host", addr, "-o", "json", "wait", "--food1", "100", "--grill-within", "10", "-i", "1s")
	if res.code != ExitOK {
		t.Fatalf("wait: exit %d: %s", res.code, res.stderr)
	}
	got := decode(t, res.stdout)
	status, _ := got["status"].(map[string]any)
	if got["met"] != true || status["food1_temp"].(float64) < 100 {
		t.Errorf("unexpected result: %s", res.stdout)
	}

	// Food probe 2 is unplugged, so this can only end at the deadline.
	res = run(t, cfg, "--host", addr, "-o", "json", "wait", "--food2", "100", "-i", "1s", "--deadline", "2s")
	if res.code != ExitDeadline {
		t.Fatalf("wait past its deadline: exit %d, want %d: %s", res.code, ExitDeadline, res.stderr)
	}
	if decode(t, res.stdout)["met"] != false {
		t.Errorf("a missed deadline should still report the last reading: %s", res.stdout)
	}
	errObj, _ := decode(t, res.stderr)["error"].(map[string]any)
	if errObj["code"] != "deadline" {
		t.Errorf("error code = %v, want deadline", errObj["code"])
	}

	// --any: the unplugged probe does not block the one that is reading.
	res = run(t, cfg, "--host", addr, "wait", "--any", "--food2", "100", "--food1", "50", "-i", "1s")
	if res.code != ExitOK || !strings.Contains(res.stdout, "reached after") {
		t.Errorf("wait --any: exit %d, %q %s", res.code, res.stdout, res.stderr)
	}
}

func TestWaitUsage(t *testing.T) {
	dev := smobottest.New(t)
	for _, args := range [][]string{
		{"wait"},
		{"wait", "--food1", "hot"},
		{"wait", "--state", "sleeping"},
		{"wait", "--food1", "200", "-i", "10ms"},
	} {
		if res := run(t, tempConfig(t), append([]string{"--host", dev.Host()}, args...)...); res.code != ExitUsage {
			t.Errorf("%v: exit %d, want %d: %s", args, res.code, ExitUsage, res.stderr)
		}
	}
}

func TestWaitHold(t *testing.T) {
	dev := smobottest.New(t) // grill 229, setpoint 250, food1 203
	start := time.Now()
	res := run(t, tempConfig(t), "--host", dev.Host(), "wait", "--food1", "203", "--for", "2s", "-i", "1s")
	if res.code != ExitOK {
		t.Fatalf("exit %d: %s", res.code, res.stderr)
	}
	if held := time.Since(start); held < 2*time.Second {
		t.Errorf("returned after %s, before the condition had held for 2s", held)
	}
}

func TestWifi(t *testing.T) {
	dev := smobottest.New(t)
	res := run(t, tempConfig(t), "--host", dev.Host(), "-o", "json", "wifi")
	got := decode(t, res.stdout)
	if res.code != ExitOK || got["ssid"] != "backyard" || got["signal_dbm"] != -61.0 || got["connected"] != true {
		t.Fatalf("wifi: exit %d, %s %s", res.code, res.stdout, res.stderr)
	}
	if _, listed := got["networks"]; listed {
		t.Errorf("the scan list should only appear with --networks: %s", res.stdout)
	}
	// The device must never be asked to rescan: that can drop it off Wi-Fi.
	if !slices.Contains(dev.Requests(), "POST /ajax/get-networks reconnect=false") {
		t.Errorf("requests = %v, want a single reconnect=false read", dev.Requests())
	}

	res = run(t, tempConfig(t), "--host", dev.Host(), "wifi", "--networks")
	for _, want := range []string{"backyard", "-61 dBm (good)", "neighbour", "-88 dBm"} {
		if !strings.Contains(res.stdout, want) {
			t.Errorf("wifi --networks output lacks %q:\n%s", want, res.stdout)
		}
	}
}

func TestWatchLogAndSummary(t *testing.T) {
	dev := smobottest.New(t)
	cfg := tempConfig(t)
	log := filepath.Join(t.TempDir(), "cook.jsonl")

	res := run(t, cfg, "--host", dev.Host(), "watch", "--log", log, "-i", "1s", "-n", "2")
	if res.code != ExitOK {
		t.Fatalf("watch --log: exit %d: %s", res.code, res.stderr)
	}
	// Appending, not truncating: a restarted watch continues the same log.
	if res := run(t, cfg, "--host", dev.Host(), "-o", "json", "watch", "--log", log, "-n", "1"); res.code != ExitOK {
		t.Fatalf("second watch --log: exit %d: %s", res.code, res.stderr)
	}

	res = run(t, cfg, "-o", "json", "summary", log, "--food1-target", "203")
	if res.code != ExitOK {
		t.Fatalf("summary: exit %d: %s", res.code, res.stderr)
	}
	got := decode(t, res.stdout)
	food1, _ := got["food1"].(map[string]any)
	if got["readings"] != 3.0 || food1["last"] != 203.0 || food1["reached"] != true || got["food2"] != nil {
		t.Errorf("unexpected summary: %s", res.stdout)
	}

	res = run(t, cfg, "summary", log)
	for _, want := range []string{"3 readings", "229°F now", "setpoint 250°F", "Food 1", "Damper"} {
		if !strings.Contains(res.stdout, want) {
			t.Errorf("summary output lacks %q:\n%s", want, res.stdout)
		}
	}

	if res := run(t, cfg, "summary", filepath.Join(t.TempDir(), "missing.jsonl")); res.code != ExitUsage {
		t.Errorf("summary of a missing file: exit %d, want %d", res.code, ExitUsage)
	}
	if res := run(t, cfg, "summary"); res.code != ExitUsage {
		t.Errorf("summary without a file: exit %d, want %d", res.code, ExitUsage)
	}
}

func TestServe(t *testing.T) {
	dev := smobottest.New(t)
	addr := freePort(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	t.Setenv("SMOBOTCTL_CONFIG", tempConfig(t))
	go func() {
		args := []string{"smobotctl", "--host", dev.Host(), "--timeout", "1s", "serve", "--listen", addr, "-i", "1s"}
		done <- Run(ctx, args, io.Discard, io.Discard, Build{})
	}()
	t.Cleanup(func() {
		cancel()
		if code := <-done; code != ExitOK {
			t.Errorf("serve exited %d", code)
		}
	})
	get := func(route string) (int, string) {
		t.Helper()
		var lastErr error
		for range 100 {
			resp, err := http.Get("http://" + addr + route)
			if err != nil {
				lastErr = err
				time.Sleep(20 * time.Millisecond)
				continue
			}
			defer func() { _ = resp.Body.Close() }()
			body, _ := io.ReadAll(resp.Body)
			return resp.StatusCode, string(body)
		}
		t.Fatalf("GET %s: %v", route, lastErr)
		return 0, ""
	}

	code, metrics := get("/metrics")
	if code != http.StatusOK {
		t.Fatalf("/metrics: %d", code)
	}
	host := dev.Host()
	for _, want := range []string{
		fmt.Sprintf(`smobot_up{host=%q} 1`, host),
		fmt.Sprintf(`smobot_grill_temperature{host=%q,unit="f"} 229`, host),
		fmt.Sprintf(`smobot_setpoint_temperature{host=%q,unit="f"} 250`, host),
		fmt.Sprintf(`smobot_food_temperature{host=%q,unit="f",probe="1"} 203`, host),
		fmt.Sprintf(`smobot_damper_percent{host=%q} 52`, host),
		fmt.Sprintf(`smobot_lid_open{host=%q} 0`, host),
	} {
		if !strings.Contains(metrics, want) {
			t.Errorf("/metrics lacks %s\n%s", want, metrics)
		}
	}
	// An unplugged probe is absent, not zero.
	if strings.Contains(metrics, `probe="2"`) {
		t.Errorf("/metrics exports the unplugged probe:\n%s", metrics)
	}
	if code, body := get("/status"); code != http.StatusOK || decode(t, body)["grill_temp"] != 229.0 {
		t.Errorf("/status: %d %s", code, body)
	}
	if code, _ := get("/healthz"); code != http.StatusOK {
		t.Errorf("/healthz: %d", code)
	}

	// Once the device goes away, temperatures stop being exported.
	dev.Close()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if _, metrics = get("/metrics"); strings.Contains(metrics, fmt.Sprintf(`smobot_up{host=%q} 0`, host)) {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if !strings.Contains(metrics, "} 0\n") || strings.Contains(metrics, "smobot_grill_temperature") {
		t.Errorf("after the device went away, /metrics should report down and no temperatures:\n%s", metrics)
	}
	if code, _ := get("/healthz"); code != http.StatusServiceUnavailable {
		t.Errorf("/healthz with the device gone: %d, want 503", code)
	}
}

func TestServeFailsFast(t *testing.T) {
	res := run(t, tempConfig(t), "--host", freePort(t), "--timeout", "1s", "serve", "--listen", freePort(t))
	if res.code != ExitUnreachable {
		t.Errorf("serve against a dead host: exit %d, want %d", res.code, ExitUnreachable)
	}
}

// init writes a repository whose smobotctl.yaml is then the config for
// commands run anywhere inside it, and running it again changes nothing the
// user owns.
func TestInitAndProjectConfig(t *testing.T) {
	dev := smobottest.New(t)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	repo := filepath.Join(t.TempDir(), "cooking")

	res := run(t, "", "-o", "json", "--host", dev.Host(), "init", repo)
	if res.code != ExitOK {
		t.Fatalf("init: exit %d: %s", res.code, res.stderr)
	}
	out := decode(t, res.stdout)
	if n := len(out["created"].([]any)); n != len(projectFiles)+1 {
		t.Errorf("init created %d files, want %d: %s", n, len(projectFiles)+1, res.stdout)
	}
	for _, f := range []string{
		"smobotctl.yaml", "AGENTS.md", "CLAUDE.md", ".mcp.json", "notes/preferences.md",
		"recipes/README.md", "cooks/README.md",
		".claude/skills/smobotctl/SKILL.md", ".claude/skills/bbq-cooking/references/beef.md",
	} {
		if _, err := os.Stat(filepath.Join(repo, filepath.FromSlash(f))); err != nil {
			t.Errorf("init did not write %s: %v", f, err)
		}
	}

	// From a directory below the repository, with no --host and no user config.
	deep := filepath.Join(repo, "cooks", "2026-07-04-brisket")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(deep)
	if res := run(t, "", "setpoint", "get"); res.code != ExitOK || strings.TrimSpace(res.stdout) != "250°F" {
		t.Errorf("setpoint get in the repository: exit %d, %q, %s", res.code, res.stdout, res.stderr)
	}
	res = run(t, "", "config", "path")
	if got, want := strings.TrimSpace(res.stdout), filepath.Join(repo, "smobotctl.yaml"); !sameFile(got, want) {
		t.Errorf("config path = %q, want %q", got, want)
	}
	// watch --log creates the cook's directory.
	if res := run(t, "", "watch", "-n", "1", "--log", "new/log.jsonl"); res.code != ExitOK {
		t.Errorf("watch --log into a new directory: exit %d: %s", res.code, res.stderr)
	}
	// An explicit --config still wins.
	if res := run(t, tempConfig(t), "status"); res.code != ExitNoDevice {
		t.Errorf("status with an empty explicit config: exit %d, want %d", res.code, ExitNoDevice)
	}

	// A second run keeps the user's edits.
	notes := filepath.Join(repo, "notes", "preferences.md")
	if err := os.WriteFile(notes, []byte("medium rare\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res = run(t, "", "-o", "json", "init", repo)
	if res.code != ExitOK {
		t.Fatalf("second init: exit %d: %s", res.code, res.stderr)
	}
	if n := len(decode(t, res.stdout)["created"].([]any)); n != 0 {
		t.Errorf("second init created %d files: %s", n, res.stdout)
	}
	if data, _ := os.ReadFile(notes); string(data) != "medium rare\n" {
		t.Errorf("second init replaced notes/preferences.md: %q", data)
	}
}

func sameFile(a, b string) bool {
	ra, errA := filepath.EvalSymlinks(a)
	rb, errB := filepath.EvalSymlinks(b)
	return errA == nil && errB == nil && ra == rb
}
