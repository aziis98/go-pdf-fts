package ui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/aziis98/pdf-fts/internal/database"
	"github.com/charmbracelet/x/ansi"
)

const searchLabel = "Search "

// UI handles the interactive terminal user interface
type UI struct {
	db      *database.DB
	verbose bool
}

// New creates a new UI handler
func New(db *database.DB, verbose bool) *UI {
	return &UI{
		db:      db,
		verbose: verbose,
	}
}

// HandleLiveSearchCommand starts the interactive live search interface
func (u *UI) HandleLiveSearchCommand(fullscreen bool) error {
	model := u.initialLiveSearchModel(fullscreen)

	program := tea.NewProgram(model)
	_, err := program.Run()
	return err
}

// --- Bubble Tea Model for Live Search ---

type liveSearchModel struct {
	textInput           textinput.Model
	spinner             spinner.Model
	viewport            viewport.Model
	searching           bool
	fullscreen          bool
	quitting            bool
	width               int
	height              int
	err                 error
	db                  *database.DB
	verbose             bool
	results             []fileResult
	lastNonEmptyResults []fileResult
	indexedFiles        []fileResult
	indexLoaded         bool
	indexErr            error
	cards               string
	viewportDirty       bool
	viewportStatus      string
	query               string
	hasDarkBackground   bool
}

type searchResultsMsg struct {
	results []fileResult
	query   string
	err     error
}

type indexedFilesMsg struct {
	files []fileResult
	err   error
}

func (u *UI) initialLiveSearchModel(fullscreen bool) liveSearchModel {
	ti := textinput.New()
	ti.Placeholder = "Search PDFs..."
	ti.Focus()
	ti.CharLimit = 156

	s := spinner.New()
	s.Spinner = spinner.Dot
	vp := viewport.New()
	vp.SetHorizontalStep(0)
	if !fullscreen {
		vp.KeyMap.Up.SetKeys("up")
		vp.KeyMap.Down.SetKeys("down")
		vp.KeyMap.PageUp.SetKeys("pgup")
		vp.KeyMap.PageDown.SetKeys("pgdown")
		vp.KeyMap.HalfPageUp.SetEnabled(false)
		vp.KeyMap.HalfPageDown.SetEnabled(false)
	}

	model := liveSearchModel{
		textInput:           ti,
		spinner:             s,
		viewport:            vp,
		fullscreen:          fullscreen,
		db:                  u.db,
		verbose:             u.verbose,
		results:             []fileResult{},
		lastNonEmptyResults: []fileResult{},
		hasDarkBackground:   true,
	}
	model.resize(80, 24)
	return model
}

func (m *liveSearchModel) resize(width, height int) {
	m.width, m.height = max(1, width), max(1, height)
	searchWidth := m.width - ansi.StringWidth(m.controls())
	m.textInput.SetWidth(max(1, searchWidth-len(searchLabel)-ansi.StringWidth(m.textInput.Prompt)-2))
	m.viewport.SetWidth(m.width)
}

func (m liveSearchModel) controls() string {
	switch {
	case m.width >= 42:
		return "↑↓ scroll · Esc quit"
	case m.width >= 25:
		return "Esc quit"
	default:
		return ""
	}
}

func (m liveSearchModel) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, m.spinner.Tick, tea.RequestBackgroundColor, m.loadIndexedFiles)
}

func (m liveSearchModel) loadIndexedFiles() tea.Msg {
	if m.db == nil {
		return indexedFilesMsg{err: fmt.Errorf("database not initialized")}
	}
	paths, err := m.db.IndexedPaths()
	if err != nil {
		return indexedFilesMsg{err: err}
	}
	files := make([]fileResult, 0, len(paths))
	for _, path := range paths {
		files = append(files, fileResult{Path: path})
	}
	return indexedFilesMsg{files: files}
}

func (m liveSearchModel) browsingIndex() bool {
	return strings.TrimSpace(m.textInput.Value()) == ""
}

func (m liveSearchModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var stickToBottom bool

	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		m.hasDarkBackground = msg.IsDark()
		m.textInput.SetStyles(textinput.DefaultStyles(m.hasDarkBackground))
		m.refreshCards()

	case tea.WindowSizeMsg:
		stickToBottom = !m.fullscreen && !m.browsingIndex() && m.viewport.AtBottom()
		m.resize(msg.Width, msg.Height)
		m.refreshCards()

	case indexedFilesMsg:
		m.indexedFiles, m.indexErr, m.indexLoaded = msg.files, msg.err, true
		if m.browsingIndex() {
			m.refreshCards()
		}

	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		case "enter":
			// Handle item selection here if needed
			return m, nil
		case "up", "k":
			if m.fullscreen {
				m.viewport.ScrollUp(1)
			}
		case "down", "j":
			if m.fullscreen {
				m.viewport.ScrollDown(1)
			}
		case "home":
			// Go to top
			m.viewport.GotoTop()
		case "end":
			// Go to bottom
			m.viewport.GotoBottom()
		case "pgup":
			if m.fullscreen {
				m.viewport.PageUp()
			}
		}

	case searchResultsMsg:
		if msg.query != m.textInput.Value() {
			return m, nil
		}
		m.searching = false
		m.query = msg.query
		m.err = msg.err

		// Implement heuristic: keep last non-empty results if current search produces no results
		if len(msg.results) > 0 {
			// New search has results, use them and save as last non-empty
			m.results = msg.results
			m.lastNonEmptyResults = msg.results
		} else {
			// New search has no results, keep the last non-empty results if they exist
			if len(m.lastNonEmptyResults) > 0 {
				m.results = m.lastNonEmptyResults
			} else {
				m.results = []fileResult{}
			}
		}

		m.refreshCards()
		stickToBottom = !m.fullscreen
		if m.fullscreen {
			m.viewport.GotoTop()
		}
	}

	// Update text input
	var cmd tea.Cmd
	oldValue := m.textInput.Value()
	m.textInput, cmd = m.textInput.Update(msg)
	cmds = append(cmds, cmd)

	// Trigger search if text changed
	newValue := m.textInput.Value()
	if oldValue != newValue {
		if strings.TrimSpace(newValue) == "" {
			m.searching = false
			m.results = nil
			m.lastNonEmptyResults = nil
			m.err = nil
			m.refreshCards()
			m.viewport.GotoTop()
		} else {
			if strings.TrimSpace(oldValue) == "" {
				m.refreshCards()
				m.viewport.GotoTop()
			}
			m.searching = true
			cmds = append(cmds, m.performSearchCmd(newValue))
		}
	}

	// Update spinner
	m.spinner, cmd = m.spinner.Update(msg)
	cmds = append(cmds, cmd)

	// Update viewport
	m.updateViewport()
	if stickToBottom {
		m.viewport.GotoBottom()
	}
	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m *liveSearchModel) refreshCards() {
	m.cards = m.renderResults()
	m.viewportDirty = true
}

func (m *liveSearchModel) updateViewport() {
	status := m.status()
	if !m.viewportDirty && m.viewportStatus == status {
		return
	}
	m.viewportDirty, m.viewportStatus = false, status
	content := m.cards
	if status != "" {
		status = ansi.Truncate(status, m.width, "…")
		if content == "" {
			content = status
		} else {
			content = status + "\n" + content
		}
	}

	rows := 0
	if content != "" {
		rows = strings.Count(content, "\n") + 1
	}
	if m.fullscreen {
		m.viewport.SetHeight(min(rows, m.height-1))
	} else {
		m.viewport.SetHeight(max(0, m.height*3/4-1))
		if rows > 0 && rows < m.viewport.Height() {
			content = strings.Repeat("\n", m.viewport.Height()-rows) + content
		}
	}
	m.viewport.SetContent(content)
}

func (m liveSearchModel) View() tea.View {
	lightDark := lipgloss.LightDark(m.hasDarkBackground)
	accent := lipgloss.NewStyle().Foreground(lightDark(lipgloss.Color("#23516d"), lipgloss.Color("#98c9e5")))
	muted := lipgloss.NewStyle().Foreground(lightDark(lipgloss.Color("#4b5965"), lipgloss.Color("#b1bdc7")))
	search := accent.Bold(true).Render(searchLabel) + m.textInput.View()
	help := m.controls()
	header := ansi.Truncate(search, m.width, "")
	if help != "" {
		searchWidth := m.width - ansi.StringWidth(help)
		header = ansi.Truncate(search, searchWidth-1, "")
		header += strings.Repeat(" ", searchWidth-ansi.StringWidth(header)) + muted.Render(help)
	}

	content := header
	if m.viewport.Height() > 0 {
		if m.fullscreen {
			content += "\n" + m.viewport.View()
		} else {
			content = m.viewport.View() + "\n" + header
		}
	}
	if !m.fullscreen && m.quitting {
		// Bubble Tea clears from the last row before handing back the terminal.
		content += "\n "
	}
	view := tea.NewView(content)
	view.AltScreen = m.fullscreen
	return view
}

func (m liveSearchModel) status() string {
	if m.browsingIndex() {
		switch {
		case !m.indexLoaded:
			return m.spinner.View() + " Loading indexed files..."
		case m.indexErr != nil:
			return "Could not list indexed files: " + singleLine(m.indexErr.Error())
		case len(m.indexedFiles) == 0:
			return "No indexed files."
		case len(m.indexedFiles) == 1:
			return "1 indexed file"
		default:
			return fmt.Sprintf("%d indexed files", len(m.indexedFiles))
		}
	}
	if m.searching {
		return m.spinner.View() + " Searching..."
	}
	if m.err != nil {
		return "Error: " + singleLine(m.err.Error())
	}
	if len(m.results) > 0 {
		if len(m.results) == 1 {
			return "1 matching file"
		}
		return fmt.Sprintf("%d matching files", len(m.results))
	}
	if strings.TrimSpace(m.textInput.Value()) != "" {
		return "No results found."
	}
	return ""
}

func (m liveSearchModel) performSearchCmd(queryTerm string) tea.Cmd {
	return func() tea.Msg {
		if m.db == nil {
			return searchResultsMsg{query: queryTerm, err: fmt.Errorf("database not initialized")}
		}
		results, err := m.queryDBForLiveSearch(queryTerm, 10)
		return searchResultsMsg{results: results, query: queryTerm, err: err}
	}
}

func (m liveSearchModel) queryDBForLiveSearch(queryTerm string, limit int) ([]fileResult, error) {
	if queryTerm == "" {
		return []fileResult{}, nil
	}

	searchResults, err := m.db.Search(queryTerm, limit)
	if err != nil {
		return nil, fmt.Errorf("search query failed: %w", err)
	}

	return groupResults(searchResults), nil
}

func (m liveSearchModel) renderResults() string {
	if m.browsingIndex() {
		return renderFileCards(m.indexedFiles, "", m.viewport.Width(), m.hasDarkBackground, !m.fullscreen)
	}
	return renderFileCards(m.results, m.query, m.viewport.Width(), m.hasDarkBackground, !m.fullscreen)
}
