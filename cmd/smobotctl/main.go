// Command smobotctl monitors and controls a Smobot grill controller.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/bmorton/smobotctl/internal/cli"
)

// Set by GoReleaser / the Makefile via -ldflags.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := cli.Run(ctx, os.Args, os.Stdout, os.Stderr, cli.Build{Version: version, Commit: commit, Date: date})
	stop()
	os.Exit(code)
}
