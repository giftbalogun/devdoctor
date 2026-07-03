package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newPluginCommand() *cobra.Command {
	plugin := &cobra.Command{
		Use:   "plugin",
		Short: "Manage DevDoctor plugins",
	}
	for _, action := range []string{"install", "remove", "update", "list"} {
		action := action
		plugin.AddCommand(&cobra.Command{
			Use:   action,
			Short: fmt.Sprintf("%s plugins", action),
			RunE: func(cmd *cobra.Command, args []string) error {
				return fmt.Errorf("plugin %s is part of the planned plugin SDK and is not enabled in this build", action)
			},
		})
	}
	return plugin
}
