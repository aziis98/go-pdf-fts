package main

import (
	tea "charm.land/bubbletea/v2"
	"github.com/aziis98/pdf-fts/internal/ui"
	"github.com/aziis98/pdf-fts/internal/util"
	"github.com/spf13/cobra"
)

var interactiveCmd = &cobra.Command{
	Use:     "interactive",
	Aliases: []string{"i", "live"},
	Short:   "Interactive live search",
	Long: util.Dedent(`
		Start an interactive terminal UI for live searching through
		indexed PDF content. Provides real-time search results as you type.
	`),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Enable tea logging only when the TUI is actually used
		if cfg.Verbose {
			f, _ := tea.LogToFile("debug.log", "debug")
			defer f.Close()
		}

		uiHandler := ui.New(db, cfg.Verbose)
		fullscreen, err := cmd.Flags().GetBool("fullscreen")
		if err != nil {
			return err
		}
		return uiHandler.HandleLiveSearchCommand(fullscreen)
	},
}

func init() {
	rootCmd.AddCommand(interactiveCmd)
	interactiveCmd.Flags().Bool("fullscreen", false, "use the alternate screen and wrap longer excerpts")
}
