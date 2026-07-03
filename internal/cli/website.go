package cli

import (
	"fmt"

	"github.com/giftbalogun/devdoctor/internal/app"
	"github.com/giftbalogun/devdoctor/internal/output"
	"github.com/giftbalogun/devdoctor/pkg/checks"
	"github.com/spf13/cobra"
)

func newWebsiteCommand(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "website URL",
		Short: "Analyze website availability, performance, security, TLS, and SEO basics",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, format, err := resolveConfig(opts)
			if err != nil {
				return err
			}
			runtime := checks.Runtime{
				Timeout:         cfg.Timeout,
				Threads:         cfg.Threads,
				Proxy:           cfg.Proxy,
				UserAgent:       cfg.UserAgent,
				FollowRedirects: cfg.FollowRedirects,
				Verbose:         cfg.Verbose,
				Quiet:           cfg.Quiet,
			}
			checker, err := app.NewRegistry().Create("website", args[0], runtime)
			if err != nil {
				return err
			}
			result, err := checker.Run()
			if err != nil {
				return fmt.Errorf("website check failed: %w", err)
			}
			return output.Write(result, format, cfg.Output, cfg.Color)
		},
	}
}
