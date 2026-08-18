package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m model) View() string {
	var body string
	switch m.mode {
	case modeSend:
		body = m.viewSend()
	case modeNewPane:
		body = m.viewNewPane()
	case modeRename:
		body = m.viewRename()
	default:
		body = m.viewNormal()
	}

	if m.termWidth > 0 && m.termHeight > 0 {
		return lipgloss.Place(m.termWidth, m.termHeight, lipgloss.Center, lipgloss.Center, body)
	}
	return body
}

func (m model) viewNormal() string {
	help := m.renderHelp(
		[2]string{"tab", "select"}, [2]string{"hjkl", "×" + resizeSm}, [2]string{"HJKL", "×" + resizeLg},
		[2]string{"alt+hjkl", "swap"}, [2]string{"s", "send"}, [2]string{"n", "new"},
		[2]string{"r", "rename"}, [2]string{"q", "quit"})

	gw, gh := m.gridSize(3 + countRows(help) + m.statusRows())
	layout := layoutBorderStyle.Render(renderLayout(layoutSpec{
		panes:      m.panes,
		winWidth:   m.winWidth,
		winHeight:  m.winHeight,
		gridWidth:  gw,
		gridHeight: gh,
		selectedID: m.selectedID(),
	}))

	return joinRows(m.renderTitle(""), layout, m.renderStatus(),
		spacerRow, centerBlock(help, lipgloss.Width(layout)), spacerRow)
}

func (m model) viewSend() string {
	help := m.renderHelp(
		[2]string{"tab/index", "window"}, [2]string{"hjkl", "side"}, [2]string{"f", "span"},
		[2]string{"p", "target pane"}, [2]string{"enter", "send"}, [2]string{"esc", "cancel"})

	preview := m.renderPreview(m.selectedID(), 4+len(m.windows)+countRows(help)+m.statusRows())

	return joinRows(m.renderTitle("send "+m.selectedID()), m.renderWindowList(),
		preview, m.renderPlacement(), m.renderStatus(),
		spacerRow, centerBlock(help, lipgloss.Width(preview)), spacerRow)
}

func (m model) viewNewPane() string {
	help := m.renderHelp(
		[2]string{"hjkl", "side"}, [2]string{"f", "span"}, [2]string{"p", "target pane"},
		[2]string{"enter", "create"}, [2]string{"esc", "cancel"})

	preview := m.renderPreview("new", 4+countRows(help)+m.statusRows())

	return joinRows(m.renderTitle("new pane"), preview, m.renderPlacement(), m.renderStatus(),
		spacerRow, centerBlock(help, lipgloss.Width(preview)), spacerRow)
}

func (m model) viewRename() string {
	help := m.renderHelp([2]string{"enter", "commit"}, [2]string{"esc", "cancel"})

	gw, gh := m.gridSize(4 + countRows(help))
	layout := layoutBorderStyle.Render(renderLayout(layoutSpec{
		panes:      m.panes,
		winWidth:   m.winWidth,
		winHeight:  m.winHeight,
		gridWidth:  gw,
		gridHeight: gh,
		selectedID: m.selectedID(),
	}))
	input := inputStyle.Render("› " + m.renameBuf + "█")

	return joinRows(m.renderTitle("rename window"), layout, input,
		spacerRow, centerBlock(help, lipgloss.Width(layout)), spacerRow)
}

// Target window layout with the incoming pane drawn in, the panes it displaces
// shrunk into the space they keep.
func (m model) renderPreview(ghostLabel string, chromeRows int) string {
	base := m.placementBase()
	ghost := placementRect(base, m.place.side)
	comp := complementRect(base, ghost, m.place.side)
	gw, gh := m.gridSize(chromeRows)

	return layoutBorderStyle.Render(renderLayout(layoutSpec{
		panes:      squeezePanes(m.targetPanes, base, comp),
		winWidth:   m.targetWinWidth,
		winHeight:  m.targetWinHeight,
		gridWidth:  gw,
		gridHeight: gh,
		selectedID: m.highlightedTargetID(),
		ghost:      &ghost,
		ghostLabel: ghostLabel,
	}))
}

// Grid dimensions for the popup, leaving room for the border and for chromeRows
// lines of title, status and help around it.
func (m model) gridSize(chromeRows int) (int, int) {
	width := m.termWidth - 4
	height := m.termHeight - chromeRows - 2
	return imax(width, minGridW), imax(height, minGridH)
}

func (m model) renderTitle(suffix string) string {
	title := titleStyle.Render("pane manager")
	if suffix == "" {
		return title
	}
	return title + helpStyle.Render("  ·  "+suffix)
}

// Only failures get a line: what worked is visible in the layout itself.
func (m model) renderStatus() string {
	if !m.isError {
		return ""
	}
	return statusErrStyle.Render("✗ " + m.status)
}

// Stacks the rows that have content, so an absent one costs no line.
func joinRows(rows ...string) string {
	kept := make([]string, 0, len(rows))
	for _, row := range rows {
		if row != "" {
			kept = append(kept, row)
		}
	}
	return lipgloss.JoinVertical(lipgloss.Left, kept...)
}

// Rows renderStatus takes, so the preview grid can claim the space when there
// is nothing to report.
func (m model) statusRows() int {
	if m.isError {
		return 1
	}
	return 0
}

func paneCount(count int) string {
	if count == 1 {
		return "1 pane"
	}
	return fmt.Sprintf("%d panes", count)
}

// Help entries as bright keys against dim labels on a single line, wrapped onto
// as many lines as the popup width needs.
func (m model) renderHelp(entries ...[2]string) string {
	width := m.termWidth
	if width <= 0 {
		width = minGridW
	}
	separator := dimStyle.Render("  ·  ")
	separatorWidth := lipgloss.Width(separator)

	var lines []string
	line, lineWidth := "", 0
	for _, e := range entries {
		entry := keyStyle.Render(e[0]) + " " + dimStyle.Render(e[1])
		entryWidth := lipgloss.Width(entry)

		switch {
		case line == "":
			line, lineWidth = entry, entryWidth
		case lineWidth+separatorWidth+entryWidth > width:
			lines = append(lines, line)
			line, lineWidth = entry, entryWidth
		default:
			line += separator + entry
			lineWidth += separatorWidth + entryWidth
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// A blank row joinRows keeps, unlike an empty string.
const spacerRow = " "

func centerBlock(block string, width int) string {
	return lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Render(block)
}

func countRows(block string) int {
	if block == "" {
		return 0
	}
	return strings.Count(block, "\n") + 1
}

func (m model) renderPlacement() string {
	target := m.place.label()
	if !m.place.full {
		target += " in " + m.targetPaneID()
	}
	return placementStyle.Render(target)
}

// Target window rows, the aimed-at one marked and coloured.
func (m model) renderWindowList() string {
	var sb strings.Builder
	for i, w := range m.windows {
		row := fmt.Sprintf("%s  %s  %s", w.index, w.name, paneCount(w.panes))
		if i == m.targetIdx {
			sb.WriteString(listActiveStyle.Render("› " + row))
		} else {
			sb.WriteString(listStyle.Render("  " + row))
		}
		sb.WriteRune('\n')
	}
	return strings.TrimRight(sb.String(), "\n")
}

// The pane a nested split would divide, highlighted in the preview. Nothing is
// highlighted when the incoming pane spans the whole window.
func (m model) highlightedTargetID() string {
	if m.place.full {
		return ""
	}
	return m.targetPaneID()
}
