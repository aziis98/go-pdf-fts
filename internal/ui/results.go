package ui

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/aziis98/pdf-fts/internal/database"
	"github.com/charmbracelet/x/ansi"
)

var spaceNormalizer = regexp.MustCompile(`\s+`)

type fileResult struct {
	Path  string
	Pages []pageResult
}

type pageResult struct {
	PageNum int
	Snippet string
}

// RenderSearchResults formats ranked matches and returns the number of distinct files.
func RenderSearchResults(results []database.SearchResult, query string, width int, hasDarkBackground bool) (string, int) {
	files := groupResults(results)
	return renderFileCards(files, query, width, hasDarkBackground, false), len(files)
}

func groupResults(searchResults []database.SearchResult) []fileResult {
	resultIndices := make(map[string]int)
	var groupedResults []fileResult

	for _, result := range searchResults {
		index, exists := resultIndices[result.Path]
		if !exists {
			index = len(groupedResults)
			resultIndices[result.Path] = index
			groupedResults = append(groupedResults, fileResult{Path: result.Path})
		}

		pageRes := pageResult{
			PageNum: result.PageNum,
			Snippet: result.Snippet,
		}
		groupedResults[index].Pages = append(groupedResults[index].Pages, pageRes)
	}

	return groupedResults
}

func renderFileCards(files []fileResult, query string, width int, hasDarkBackground, compact bool) string {
	lightDark := lipgloss.LightDark(hasDarkBackground)
	cardBackground := lightDark(lipgloss.Color("#f1f1f1"), lipgloss.Color("#262626"))
	headerBackground := lightDark(lipgloss.Color("#e2e2e2"), lipgloss.Color("#343434"))
	textColor := lightDark(lipgloss.Color("#242424"), lipgloss.Color("#e8e8e8"))
	cardPen := ansi.NewStyle().BackgroundColor(cardBackground).ForegroundColor(textColor).String()
	headerPen := ansi.NewStyle().BackgroundColor(headerBackground).ForegroundColor(textColor).String()
	pathStyle := lipgloss.NewStyle().Foreground(lightDark(lipgloss.Color("#4b5965"), lipgloss.Color("#b1bdc7")))
	pageStyle := lipgloss.NewStyle().
		Foreground(lightDark(lipgloss.Color("#23516d"), lipgloss.Color("#98c9e5"))).
		Bold(true)
	titleStyle := lipgloss.NewStyle().Bold(true)

	width = max(1, width-1)
	var lines []string
	addRow := func(pen, text string) {
		text = ansi.Truncate(text, width, "…")
		padding := strings.Repeat(" ", width-ansi.StringWidth(text))
		// Restore the card colors after a styled segment resets them.
		lines = append(lines, pen+strings.ReplaceAll(text, ansi.ResetStyle, ansi.ResetStyle+pen)+padding+ansi.ResetStyle)
	}

	browsing := query == ""
	fileOrder := slices.All(files)
	if compact && !browsing {
		fileOrder = slices.Backward(files)
	}
	for _, file := range fileOrder {
		if len(lines) > 0 && !browsing {
			lines = append(lines, "")
		}
		title := " " + titleStyle.Render(singleLine(filepath.Base(file.Path)))
		if dir := filepath.Dir(file.Path); dir != "." {
			title += "  " + pathStyle.Render(singleLine(dir))
		}
		addRow(headerPen, title)
		pageOrder := slices.All(file.Pages)
		if compact {
			pageOrder = slices.Backward(file.Pages)
		}
		for _, page := range pageOrder {
			label := fmt.Sprintf("  p.%-4d ", page.PageNum)
			snippet := highlightMatches(singleLine(page.Snippet), query, lightDark)
			if compact || width <= len(label) {
				addRow(cardPen, pageStyle.Render(label)+snippet)
				continue
			}
			for line := range strings.SplitSeq(lipgloss.Wrap(snippet, width-len(label), ""), "\n") {
				addRow(cardPen, pageStyle.Render(label)+line)
				label = strings.Repeat(" ", len(label))
			}
		}
	}
	return strings.Join(lines, "\n")
}

func singleLine(text string) string {
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, ansi.Strip(text))
	return strings.TrimSpace(spaceNormalizer.ReplaceAllString(text, " "))
}

func highlightMatches(snippet, queryTerm string, lightDark lipgloss.LightDarkFunc) string {
	highlightStyle := lipgloss.NewStyle().
		Background(lightDark(lipgloss.Color("#ffdf91"), lipgloss.Color("#685023"))).
		Foreground(lightDark(lipgloss.Color("#302000"), lipgloss.Color("#fff1c8"))).
		Bold(true)

	// Handle SQLite FTS highlighting markers [HL] and [/HL]
	highlighted := regexp.MustCompile(`\[HL\](.*?)\[/HL\]`).ReplaceAllStringFunc(snippet, func(match string) string {
		text := regexp.MustCompile(`\[HL\](.*?)\[/HL\]`).FindStringSubmatch(match)
		if len(text) > 1 {
			return highlightStyle.Render(text[1])
		}
		return match
	})

	// If no FTS markers, try to highlight the query term manually
	if highlighted == snippet && queryTerm != "" {
		words := strings.Fields(strings.ToLower(queryTerm))
		for _, word := range words {
			if len(word) > 2 {
				re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(word) + `\b`)
				highlighted = re.ReplaceAllStringFunc(highlighted, func(match string) string {
					return highlightStyle.Render(match)
				})
			}
		}
	}

	return highlighted
}
