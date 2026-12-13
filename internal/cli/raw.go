package cli

import (
	"context"
	"net/http"
	"strings"

	"github.com/urfave/cli/v3"
)

func rawCommand() *cli.Command {
	return &cli.Command{
		Name:      "raw",
		Usage:     "send a request to the device's /ajax/ API and print the response body",
		ArgsUsage: "[path]",
		Description: "An escape hatch for endpoints smobotctl does not model. The path is\n" +
			"relative to /ajax/ and defaults to `smobot`, the status payload. The body\n" +
			"is printed exactly as the device sent it.",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "method", Aliases: []string{"X"}, Usage: "HTTP method (default GET, or POST with --data)"},
			&cli.StringFlag{Name: "data", Usage: "request body, sent form-encoded (e.g. setpoint=225) as the device expects"},
			&cli.StringFlag{Name: "content-type", Usage: "Content-Type for --data", Value: "application/x-www-form-urlencoded"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.NArg() > 1 {
				return usageErrorf("raw takes at most one path")
			}
			path := "smobot"
			if cmd.NArg() == 1 {
				path = cmd.Args().First()
			}
			var body []byte
			contentType := ""
			method := strings.ToUpper(cmd.String("method"))
			if cmd.IsSet("data") {
				body = []byte(cmd.String("data"))
				contentType = cmd.String("content-type")
				if method == "" {
					method = http.MethodPost
				}
			}
			if method == "" {
				method = http.MethodGet
			}
			t, err := resolveTarget(cmd)
			if err != nil {
				return err
			}
			resp, err := t.Do(ctx, method, path, contentType, body)
			if err != nil {
				return err
			}
			w := cmd.Root().Writer
			if _, err := w.Write(resp); err != nil {
				return err
			}
			if len(resp) > 0 && resp[len(resp)-1] != '\n' {
				_, err = w.Write([]byte("\n"))
			}
			return err
		},
	}
}
