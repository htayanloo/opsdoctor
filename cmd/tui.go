package cmd

import (
	"github.com/spf13/cobra"
)

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Launch the interactive DevOps TUI workbench",
	RunE: func(cmd *cobra.Command, args []string) error {
		return launchTUI()
	},
}

func init() {
	rootCmd.AddCommand(tuiCmd)
}
