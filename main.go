package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.termWidth = msg.Width
		m.termHeight = msg.Height
		return m, nil
	case tea.KeyMsg:
		m.isError = false
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit

		// Cycle selection through all panes in the window.
		case "tab":
			if len(m.panes) > 0 {
				m.selectedIdx = (m.selectedIdx + 1) % len(m.panes)
				m.status = fmt.Sprintf("selected %s", m.selectedID())
			}
		case "shift+tab":
			if len(m.panes) > 0 {
				m.selectedIdx = (m.selectedIdx - 1 + len(m.panes)) % len(m.panes)
				m.status = fmt.Sprintf("selected %s", m.selectedID())
			}

		// Resize selected pane ×resizeSm cells in each direction.
		case "h":
			tmuxRun("resize-pane", "-t", m.selectedID(), "-L", resizeSm)
			m.status = "◀  ×" + resizeSm
		case "l":
			tmuxRun("resize-pane", "-t", m.selectedID(), "-R", resizeSm)
			m.status = "▶  ×" + resizeSm
		case "k":
			tmuxRun("resize-pane", "-t", m.selectedID(), "-U", resizeSm)
			m.status = "▲  ×" + resizeSm
		case "j":
			tmuxRun("resize-pane", "-t", m.selectedID(), "-D", resizeSm)
			m.status = "▼  ×" + resizeSm

		// Resize selected pane ×resizeLg cells in each direction.
		case "H":
			tmuxRun("resize-pane", "-t", m.selectedID(), "-L", resizeLg)
			m.status = "◀  ×" + resizeLg
		case "L":
			tmuxRun("resize-pane", "-t", m.selectedID(), "-R", resizeLg)
			m.status = "▶  ×" + resizeLg
		case "K":
			tmuxRun("resize-pane", "-t", m.selectedID(), "-U", resizeLg)
			m.status = "▲  ×" + resizeLg
		case "J":
			tmuxRun("resize-pane", "-t", m.selectedID(), "-D", resizeLg)
			m.status = "▼  ×" + resizeLg

		// Swap selected pane with the adjacent pane in the given direction.
		case "alt+h":
			m.doSwap("h", "◀")
		case "alt+l":
			m.doSwap("l", "▶")
		case "alt+k":
			m.doSwap("k", "▲")
		case "alt+j":
			m.doSwap("j", "▼")
		}
		// Reload geometry after every action so the layout preview stays current.
		m.refresh()
	}
	return m, nil
}

// Swaps the selected pane with its adjacent pane in direction dir.
func (m *model) doSwap(dir, arrow string) {
	adj := m.adjacentPane(dir)
	if adj == "" {
		m.status = fmt.Sprintf("no pane %s", arrow)
		m.isError = true
		return
	}
	if err := tmuxRun("swap-pane", "-s", m.selectedID(), "-t", adj); err != nil {
		m.status = fmt.Sprintf("swap failed: %v", err)
		m.isError = true
		return
	}
	m.status = fmt.Sprintf("swapped %s", arrow)
}

func (m model) View() string {
	title := titleStyle.Render("pane manager")
	layout := layoutBorderStyle.Render(m.renderLayout())

	var status string
	if m.isError {
		status = statusErrStyle.Render("✗ " + m.status)
	} else {
		status = statusOKStyle.Render(m.status)
	}

	help := helpStyle.Render("tab select  ·  hjkl ×1  ·  HJKL ×5\nalt+hjkl swap  ·  q quit")

	ui := lipgloss.JoinVertical(lipgloss.Left, title, layout, status, help)
	if m.termWidth > 0 && m.termHeight > 0 {
		return lipgloss.Place(m.termWidth, m.termHeight, lipgloss.Center, lipgloss.Center, ui)
	}
	return ui
}

func main() {
	p := tea.NewProgram(newModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
