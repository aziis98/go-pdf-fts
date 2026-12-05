package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/aziis98/pdf-fts/internal/ui"
	"github.com/aziis98/pdf-fts/internal/util"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search for text in PDFs",
	Long: util.Dedent(`
		Search for text content within indexed PDF files using full-text search.
		Returns matching documents with highlighted snippets showing the search context.
	`),
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := strings.Join(args, " ")
		limit, _ := cmd.Flags().GetInt("limit")

		return runSearchCommand(query, limit)
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
	searchCmd.Flags().IntP("limit", "l", 5, "maximum number of results")
}

func runSearchCommand(queryTerm string, limit int) error {
	if cfg.Verbose {
		log.Printf("Search for: '%s', limit: %d", queryTerm, limit)
	}

	searchResults, err := db.Search(queryTerm, limit)
	if err != nil {
		return fmt.Errorf("search query failed: %w", err)
	}

	width := 100
	hasDarkBackground := true
	if term.IsTerminal(os.Stdout.Fd()) {
		if columns, _, err := term.GetSize(os.Stdout.Fd()); err == nil && columns > 0 {
			width = columns
		}
		if len(searchResults) > 0 && term.IsTerminal(os.Stdin.Fd()) {
			hasDarkBackground = lipgloss.HasDarkBackground(os.Stdin, os.Stdout)
		}
	}

	cards, count := ui.RenderSearchResults(searchResults, queryTerm, width, hasDarkBackground)
	title := lipgloss.NewStyle().Bold(true).Render("Search results")
	lipgloss.Println(title + fmt.Sprintf(" for %q", queryTerm))
	if count == 0 {
		lipgloss.Println("No results found.")
	} else {
		lipgloss.Println(cards)
		lipgloss.Println(fmt.Sprintf("Found %d result(s).", count))
	}
	lipgloss.Println()
	return nil
}
