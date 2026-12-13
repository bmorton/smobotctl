package cli

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/netip"
	"sort"
	"sync"
	"text/tabwriter"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/bmorton/smobotctl/internal/config"
	"github.com/bmorton/smobotctl/internal/smobot"
)

// A scan never probes more addresses than this per subnet (a /20).
const maxScanHosts = 4096

type discovered struct {
	Host    string         `json:"host"`
	SavedAs string         `json:"saved_as,omitempty"`
	Status  *smobot.Status `json:"status"`
}

func discoverCommand() *cli.Command {
	return &cli.Command{
		Name:  "discover",
		Usage: "scan the local network for Smobots",
		Description: "Looks for a web server at every address on the local subnets, asks each\n" +
			"one for a Smobot status payload, and lists the ones that answer. By\n" +
			"default it scans the network of each of this machine's private IPv4\n" +
			"addresses; use --subnet when the Smobot is on another network (an IoT\n" +
			"VLAN, say). Finding nothing is not an error: the result is an empty list\n" +
			"and exit 0.",
		Flags: []cli.Flag{
			&cli.StringSliceFlag{Name: "subnet", Usage: "CIDR to scan instead of the local subnets (repeatable)"},
			&cli.DurationFlag{
				Name:  "connect-timeout",
				Usage: "how long to wait for each address to accept a connection",
				Value: 1500 * time.Millisecond,
			},
			&cli.BoolFlag{Name: "save", Usage: "add the devices found to the config file"},
		},
		Action: discover,
	}
}

func discover(ctx context.Context, cmd *cli.Command) error {
	prefixes, err := scanPrefixes(cmd.StringSlice("subnet"))
	if err != nil {
		return err
	}
	var hosts []string
	for _, p := range prefixes {
		hosts = append(hosts, prefixHosts(p)...)
	}
	u := parseUnitsOr(cmd.String(flagUnits), fahrenheit)
	found := probeAll(ctx, hosts, cmd.Duration("connect-timeout"), cmd.Duration(flagTimeout), u)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if cmd.Bool("save") {
		if err := saveDiscovered(cmd, found); err != nil {
			return err
		}
	}
	subnets := make([]string, len(prefixes))
	for i, p := range prefixes {
		subnets[i] = p.String()
	}
	result := map[string]any{"scanned": subnets, "devices": found}
	return emit(cmd, result, func(w io.Writer) error {
		if len(found) == 0 {
			_, err := fmt.Fprintf(w, "no Smobot found on %v\n", subnets)
			return err
		}
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		_, _ = fmt.Fprintln(tw, "HOST\tSTATE\tGRILL\tSETPOINT\tSAVED AS")
		for _, d := range found {
			_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", d.Host, d.Status.State,
				formatTemp(d.Status.GrillTemp, u), formatTemp(d.Status.Setpoint, u), orDash(d.SavedAs))
		}
		return tw.Flush()
	})
}

// scanPrefixes returns the subnets to scan: the given CIDRs, or the network
// of each private IPv4 address of this machine.
func scanPrefixes(cidrs []string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, c := range cidrs {
		p, err := netip.ParsePrefix(c)
		if err != nil || !p.Addr().Is4() {
			return nil, usageErrorf("--subnet %q is not an IPv4 CIDR such as 192.168.1.0/24", c)
		}
		if 1<<(32-p.Bits()) > maxScanHosts {
			return nil, usageErrorf("--subnet %s is too large to scan; use a /20 or smaller", c)
		}
		out = append(out, p.Masked())
	}
	if len(out) > 0 {
		return out, nil
	}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil, fmt.Errorf("list network interfaces: %w", err)
	}
	seen := map[netip.Prefix]bool{}
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		addr, ok := netip.AddrFromSlice(ipnet.IP.To4())
		if !ok || !addr.IsPrivate() {
			continue
		}
		ones, _ := ipnet.Mask.Size()
		// Scan the whole network up to a /22; on anything larger, just the
		// /24 this machine is in.
		if ones < 22 {
			ones = 24
		}
		p := netip.PrefixFrom(addr, ones).Masked()
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return nil, &cliError{
			exit: ExitError, code: "no_network",
			err:  fmt.Errorf("this machine has no private IPv4 address to scan from"),
			hint: "pass --subnet <cidr>",
		}
	}
	return out, nil
}

// prefixHosts lists the usable host addresses in p.
func prefixHosts(p netip.Prefix) []string {
	var hosts []string
	for a := p.Addr(); p.Contains(a); a = a.Next() {
		hosts = append(hosts, a.String())
	}
	if p.Bits() < 31 && len(hosts) > 2 {
		hosts = hosts[1 : len(hosts)-1] // drop network and broadcast
	}
	return hosts
}

// probeAll finds the Smobots among hosts. The device can take many seconds
// to answer a request but accepts connections promptly, so each address gets
// a quick TCP connect first and only the ones listening are asked for status,
// with the full request timeout.
func probeAll(ctx context.Context, hosts []string, connectTimeout, requestTimeout time.Duration, u unit) []discovered {
	var (
		mu    sync.Mutex
		wg    sync.WaitGroup
		found = []discovered{}
		work  = make(chan string)
	)
	for range 128 {
		wg.Go(func() {
			for host := range work {
				if !listening(ctx, host, connectTimeout) {
					continue
				}
				client, err := smobot.NewClient(host, requestTimeout)
				if err != nil {
					continue
				}
				st, err := client.Status(ctx)
				if err != nil {
					continue
				}
				st.Units = string(u)
				mu.Lock()
				found = append(found, discovered{Host: host, Status: st})
				mu.Unlock()
			}
		})
	}
feed:
	for _, h := range hosts {
		select {
		case work <- h:
		case <-ctx.Done():
			break feed
		}
	}
	close(work)
	wg.Wait()
	sort.Slice(found, func(i, j int) bool { return found[i].Host < found[j].Host })
	return found
}

// listening reports whether host accepts a TCP connection on its HTTP port.
func listening(ctx context.Context, host string, timeout time.Duration) bool {
	if _, _, err := net.SplitHostPort(host); err != nil {
		host = net.JoinHostPort(host, "80")
	}
	conn, err := (&net.Dialer{Timeout: timeout}).DialContext(ctx, "tcp", host)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// saveDiscovered adds the found devices to the config under generated names
// (smobot, smobot-2, ...), skipping hosts that are already saved.
func saveDiscovered(cmd *cli.Command, found []discovered) error {
	cfg, path, err := loadConfig(cmd)
	if err != nil {
		return err
	}
	byHost := map[string]string{}
	for name, dev := range cfg.Devices {
		byHost[dev.Host] = name
	}
	changed := false
	for i := range found {
		if name, ok := byHost[found[i].Host]; ok {
			found[i].SavedAs = name
			continue
		}
		name := "smobot"
		for n := 2; ; n++ {
			if _, taken := cfg.Devices[name]; !taken {
				break
			}
			name = fmt.Sprintf("smobot-%d", n)
		}
		cfg.Devices[name] = config.Device{Host: found[i].Host, Units: cmd.String(flagUnits)}
		if cfg.Default == "" {
			cfg.Default = name
		}
		found[i].SavedAs = name
		changed = true
	}
	if !changed {
		return nil
	}
	return cfg.Save(path)
}
