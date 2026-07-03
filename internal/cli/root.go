package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/giftbalogun/devdoctor/internal/config"
	"github.com/giftbalogun/devdoctor/internal/output"
	"github.com/spf13/cobra"
)

var version = "0.1.0"

type globalOptions struct {
	json            bool
	markdown        bool
	html            bool
	output          string
	quiet           bool
	verbose         bool
	timeout         time.Duration
	threads         int
	proxy           string
	userAgent       string
	configFile      string
	followRedirects bool
	color           bool
	noColor         bool
}

func NewRootCommand() *cobra.Command {
	opts := globalOptions{timeout: 10 * time.Second, threads: 4, followRedirects: true, color: true}
	root := &cobra.Command{
		Use:           "devdoctor",
		Short:         "The Swiss Army Knife for Developers",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.PersistentFlags().BoolVar(&opts.json, "json", false, "write JSON output")
	root.PersistentFlags().BoolVar(&opts.markdown, "markdown", false, "write Markdown output")
	root.PersistentFlags().BoolVar(&opts.html, "html", false, "write HTML output")
	root.PersistentFlags().StringVar(&opts.output, "output", "", "write output to a file")
	root.PersistentFlags().BoolVar(&opts.quiet, "quiet", false, "suppress non-essential output")
	root.PersistentFlags().BoolVarP(&opts.verbose, "verbose", "v", false, "enable verbose logging")
	root.PersistentFlags().DurationVar(&opts.timeout, "timeout", 10*time.Second, "request timeout")
	root.PersistentFlags().IntVar(&opts.threads, "threads", 4, "maximum concurrent workers")
	root.PersistentFlags().StringVar(&opts.proxy, "proxy", "", "HTTP proxy URL")
	root.PersistentFlags().StringVar(&opts.userAgent, "user-agent", "", "custom user agent")
	root.PersistentFlags().StringVar(&opts.configFile, "config", "", "config file path")
	root.PersistentFlags().BoolVar(&opts.followRedirects, "follow-redirects", true, "follow HTTP redirects")
	root.PersistentFlags().BoolVar(&opts.color, "color", true, "enable colored terminal output")
	root.PersistentFlags().BoolVar(&opts.noColor, "no-color", false, "disable colored terminal output")

	root.AddCommand(newWebsiteCommand(&opts))
	root.AddCommand(newVersionCommand())
	root.AddCommand(newDoctorCommand(&opts))
	root.AddCommand(roadmapCommand("api"), roadmapCommand("ssl"), roadmapCommand("tls"), roadmapCommand("dns"), roadmapCommand("docker"), roadmapCommand("network"), roadmapCommand("server"), roadmapCommand("seo"), roadmapCommand("security"), roadmapCommand("ports"), roadmapCommand("uptime"), roadmapCommand("benchmark"), roadmapCommand("update"))
	root.AddCommand(newPluginCommand())
	return root
}

func resolveConfig(opts *globalOptions) (config.Config, output.Format, error) {
	cfg, err := config.Load(opts.configFile)
	if err != nil {
		return cfg, output.FormatTerminal, err
	}
	cfg.Output = opts.output
	cfg.Quiet = opts.quiet
	cfg.Verbose = opts.verbose
	cfg.Timeout = opts.timeout
	cfg.Threads = opts.threads
	cfg.Proxy = opts.proxy
	cfg.FollowRedirects = opts.followRedirects
	cfg.Color = opts.color && !opts.noColor
	if strings.TrimSpace(opts.userAgent) != "" {
		cfg.UserAgent = opts.userAgent
	}

	format := output.FormatTerminal
	selected := 0
	if opts.json {
		format = output.FormatJSON
		selected++
	}
	if opts.markdown {
		format = output.FormatMarkdown
		selected++
	}
	if opts.html {
		format = output.FormatHTML
		selected++
	}
	if selected > 1 {
		return cfg, format, fmt.Errorf("choose only one of --json, --markdown, or --html")
	}
	return cfg, format, nil
}

func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print DevDoctor version",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Printf("devdoctor %s\n", version)
		},
	}
}

func roadmapCommand(name string) *cobra.Command {
	return &cobra.Command{
		Use:   name,
		Short: fmt.Sprintf("%s diagnostics", strings.ToUpper(name)),
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf("%s diagnostics are on the roadmap; website diagnostics are available now", name)
		},
	}
}
