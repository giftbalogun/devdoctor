package cli

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

type doctorModel struct {
}

func (m doctorModel) Init() tea.Cmd {
	return tea.Quit
}

func (m doctorModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, tea.Quit
}

func (m doctorModel) View() string {
	return "DevDoctor is ready. Run `devdoctor website https://example.com` to start diagnostics.\n"
}

func newDoctorCommand(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Run a local DevDoctor readiness check",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, _, err := resolveConfig(opts)
			if err != nil {
				return err
			}
			if cfg.Quiet {
				return nil
			}
			program := tea.NewProgram(doctorModel{})
			if _, err := program.Run(); err != nil {
				return fmt.Errorf("run doctor view: %w", err)
			}
			return nil
		},
	}
}
