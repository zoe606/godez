package tui

import (
	"fmt"
	"strings"
	"syscall"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"godez/internal/classifier"
	"godez/internal/process"
	"godez/internal/scanner"
	"godez/internal/search"
	"godez/internal/types"
)

type mode int

const (
	modeNormal mode = iota
	modeSearch
	modeConfirm
	modeForceConfirm
)

type Model struct {
	entries     []types.PortEntry
	groups      []types.Group
	flatRows    []types.PortEntry
	cursor      int
	mode        mode
	searchInput textinput.Model
	message     string
	err         string
	killPID     int
	width       int
	height      int
}

type scanResultMsg struct {
	entries []types.PortEntry
	err     error
}

func doScan() tea.Msg {
	entries, err := scanner.Scan()
	return scanResultMsg{entries: entries, err: err}
}

func New() Model {
	ti := textinput.New()
	ti.Placeholder = "type to search..."
	ti.CharLimit = 50
	ti.Width = 30

	return Model{
		searchInput: ti,
		mode:        modeNormal,
	}
}

func (m Model) Init() tea.Cmd {
	return doScan
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case scanResultMsg:
		if msg.err != nil {
			m.err = msg.err.Error()
			return m, nil
		}
		m.err = ""
		m.entries = msg.entries
		classifier.ClassifyEntries(m.entries)
		m.applyFilter()
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	if m.mode == modeSearch {
		var cmd tea.Cmd
		m.searchInput, cmd = m.searchInput.Update(msg)
		m.applyFilter()
		return m, cmd
	}

	return m, nil
}

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.mode {
	case modeConfirm:
		return m.handleConfirmKey(msg)
	case modeForceConfirm:
		return m.handleForceConfirmKey(msg)
	case modeSearch:
		return m.handleSearchKey(msg)
	default:
		return m.handleNormalKey(msg)
	}
}

func (m *Model) handleNormalKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case isQuit(msg):
		return m, tea.Quit
	case isUp(msg):
		if m.cursor > 0 {
			m.cursor--
		}
	case isDown(msg):
		if m.cursor < len(m.flatRows)-1 {
			m.cursor++
		}
	case isKill(msg):
		if len(m.flatRows) > 0 {
			m.mode = modeConfirm
			m.message = ""
		}
	case isSearch(msg):
		m.mode = modeSearch
		m.searchInput.Focus()
		return m, textinput.Blink
	case isRefresh(msg):
		m.message = ""
		m.err = ""
		return m, doScan
	}
	return m, nil
}

func (m *Model) handleSearchKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case isEscape(msg):
		m.mode = modeNormal
		m.searchInput.SetValue("")
		m.searchInput.Blur()
		m.applyFilter()
		return m, nil
	case msg.String() == "enter":
		m.mode = modeNormal
		m.searchInput.Blur()
		return m, nil
	}

	var cmd tea.Cmd
	m.searchInput, cmd = m.searchInput.Update(msg)
	m.applyFilter()
	return m, cmd
}

func (m *Model) handleConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if isConfirmYes(msg) {
		if m.cursor >= len(m.flatRows) {
			m.mode = modeNormal
			return m, nil
		}
		entry := m.flatRows[m.cursor]
		err := process.Kill(entry.PID, process.FindOSProcess)
		if err != nil {
			m.err = fmt.Sprintf("kill %d: %s (try sudo)", entry.PID, err)
			m.mode = modeNormal
			return m, doScan
		}
		// Wait 2 seconds, check if process is still alive
		time.Sleep(2 * time.Second)
		proc, findErr := process.FindOSProcess(entry.PID)
		if findErr == nil {
			// Check if process is still alive by sending signal 0
			if err := proc.Signal(syscall.Signal(0)); err == nil {
				// Process still alive, offer force kill
				m.killPID = entry.PID
				m.mode = modeForceConfirm
				m.err = fmt.Sprintf("process %d didn't terminate after SIGTERM", entry.PID)
				return m, nil
			}
		}
		m.message = fmt.Sprintf("killed %d (%s) on port %d", entry.PID, entry.Command, entry.Port)
		m.mode = modeNormal
		return m, doScan
	}
	m.mode = modeNormal
	return m, nil
}

func (m *Model) handleForceConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if isConfirmYes(msg) {
		err := process.ForceKill(m.killPID, process.FindOSProcess)
		if err != nil {
			m.err = fmt.Sprintf("force kill %d: %s (try sudo)", m.killPID, err)
		} else {
			m.message = fmt.Sprintf("force killed %d (SIGKILL)", m.killPID)
			m.err = ""
		}
		m.mode = modeNormal
		return m, doScan
	}
	m.mode = modeNormal
	m.err = ""
	return m, nil
}

func (m *Model) applyFilter() {
	query := m.searchInput.Value()
	filtered := search.Filter(m.entries, query)
	classifier.ClassifyEntries(filtered)
	m.groups = classifier.GroupEntries(filtered)

	m.flatRows = nil
	for _, g := range m.groups {
		m.flatRows = append(m.flatRows, g.Entries...)
	}

	if m.cursor >= len(m.flatRows) {
		m.cursor = max(0, len(m.flatRows)-1)
	}
}

func (m Model) View() string {
	var b strings.Builder

	// Title bar
	title := titleStyle.Render(" godez ")
	b.WriteString(title)
	b.WriteString("\n\n")

	// Search bar
	if m.mode == modeSearch {
		b.WriteString("  Search: ")
		b.WriteString(m.searchInput.View())
	} else if m.searchInput.Value() != "" {
		b.WriteString(fmt.Sprintf("  Search: %s", m.searchInput.Value()))
	}
	b.WriteString("\n\n")

	// Error message
	if m.err != "" {
		b.WriteString("  ")
		b.WriteString(errorStyle.Render(m.err))
		b.WriteString("\n\n")
	}

	// Success message
	if m.message != "" {
		b.WriteString(fmt.Sprintf("  %s\n\n", m.message))
	}

	// Empty state
	if len(m.flatRows) == 0 {
		b.WriteString("  ")
		b.WriteString(emptyStyle.Render("No listening ports found."))
		b.WriteString("\n")
	}

	// Groups
	rowIdx := 0
	for _, g := range m.groups {
		header := fmt.Sprintf("── %s (%d) ", g.Name, len(g.Entries))
		padding := strings.Repeat("─", max(0, 50-len(header)))
		b.WriteString("  ")
		b.WriteString(groupHeaderStyle.Render(header + padding))
		b.WriteString("\n")

		// Column headers
		b.WriteString("  ")
		b.WriteString(columnHeaderStyle.Render(
			fmt.Sprintf("  %-8s %-8s %-30s %s", "PORT", "PID", "COMMAND", "UPTIME"),
		))
		b.WriteString("\n")

		for _, entry := range g.Entries {
			cursor := "  "
			if rowIdx == m.cursor {
				cursor = cursorStyle.Render("▸ ")
			}

			line := fmt.Sprintf("%-8d %-8d %-30s %s",
				entry.Port, entry.PID, truncate(entry.Command, 30), entry.Uptime)

			if rowIdx == m.cursor {
				b.WriteString(cursor + selectedRowStyle.Render(line))
			} else {
				b.WriteString(cursor + normalRowStyle.Render(line))
			}
			b.WriteString("\n")
			rowIdx++
		}
		b.WriteString("\n")
	}

	// Confirmation prompt
	if m.mode == modeConfirm && m.cursor < len(m.flatRows) {
		entry := m.flatRows[m.cursor]
		prompt := fmt.Sprintf("  Kill process %d (%s) on port %d? [y/N] ",
			entry.PID, truncate(entry.Command, 20), entry.Port)
		b.WriteString(confirmStyle.Render(prompt))
		b.WriteString("\n")
	}

	// Force kill confirmation
	if m.mode == modeForceConfirm {
		prompt := fmt.Sprintf("  Force kill (SIGKILL) process %d? [y/N] ", m.killPID)
		b.WriteString(errorStyle.Render(prompt))
		b.WriteString("\n")
	}

	// Footer
	b.WriteString("\n")
	var footer string
	switch m.mode {
	case modeSearch:
		footer = "  [enter] apply  [esc] clear"
	case modeConfirm, modeForceConfirm:
		footer = "  [y] confirm  [n/esc] cancel"
	default:
		footer = "  [/] search  [x/enter] kill  [r] refresh  [q] quit"
	}
	b.WriteString(footerStyle.Render(footer))
	b.WriteString("\n")

	return b.String()
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-1] + "…"
}
