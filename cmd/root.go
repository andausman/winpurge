// Package cmd implements the WinPurge CLI using Cobra.
package cmd

import (
	"fmt"
	"os"

	"github.com/andausman/winpurge/internal/admin"
	"github.com/andausman/winpurge/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:     "winpurge",
	Short:   "Free up disk space, instantly.",
	Long:    "WinPurge — a fast, interactive disk cleaner for Windows.",
	Version: Version,
	RunE: func(cmd *cobra.Command, args []string) error {
		m := tui.New(admin.IsAdmin())
		p := tea.NewProgram(m, tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			return fmt.Errorf("tui: %w", err)
		}
		return nil
	},
}

// Execute is the entry point called from main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
