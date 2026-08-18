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
	layout := layoutBorderStyle.Render(
		renderLayout(m.panes, m.winWidth, m.winHeight, m.selectedID(), nil, ""))
	help := helpStyle.Render(
		"tab select  ·  hjkl ×1  ·  HJKL ×5\nalt+hjkl swap  ·  s send  ·  n new  ·  r rename  ·  q quit")

	return lipgloss.JoinVertical(lipgloss.Left, m.renderTitle(""), layout, m.renderStatus(), help)
}

func (m model) viewSend() string {
	preview := m.renderPreview(m.selectedID())
	help := helpStyle.Render(
		"tab/index window  ·  hjkl side  ·  f span  ·  p target pane\nenter send  ·  esc cancel")

	return lipgloss.JoinVertical(lipgloss.Left,
		m.renderTitle("send "+m.selectedID()),
		m.renderWindowList(),
		preview,
		m.renderPlacement(),
		m.renderStatus(),
		help)
}

func (m model) viewNewPane() string {
	preview := m.renderPreview("new")
	help := helpStyle.Render(
		"hjkl side  ·  f span  ·  p target pane\nenter create  ·  esc cancel")

	return lipgloss.JoinVertical(lipgloss.Left,
		m.renderTitle("new pane"),
		preview,
		m.renderPlacement(),
		m.renderStatus(),
		help)
}

func (m model) viewRename() string {
	layout := layoutBorderStyle.Render(
		renderLayout(m.panes, m.winWidth, m.winHeight, m.selectedID(), nil, ""))
	input := inputStyle.Render("› " + m.renameBuf + "█")
	help := helpStyle.Render("enter commit  ·  esc cancel")

	return lipgloss.JoinVertical(lipgloss.Left, m.renderTitle("rename window"), layout, input, help)
}

// Target window layout with the incoming pane drawn in, the panes it displaces
// shrunk into the space they keep.
func (m model) renderPreview(ghostLabel string) string {
	base := m.placementBase()
	ghost := placementRect(base, m.place.side)
	comp := complementRect(base, ghost, m.place.side)
	panes := squeezePanes(m.targetPanes, base, comp)

	return layoutBorderStyle.Render(
		renderLayout(panes, m.targetWinWidth, m.targetWinHeight,
			m.highlightedTargetID(), &ghost, ghostLabel))
}

func (m model) renderTitle(suffix string) string {
	title := titleStyle.Render("pane manager")
	if suffix == "" {
		return title
	}
	return title + helpStyle.Render("  ·  "+suffix)
}

func (m model) renderStatus() string {
	if m.isError {
		return statusErrStyle.Render("✗ " + m.status)
	}
	return statusOKStyle.Render(m.status)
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
		row := fmt.Sprintf("%s  %s", w.index, w.name)
		if w.panes == 1 {
			row += "  1 pane"
		} else {
			row += fmt.Sprintf("  %d panes", w.panes)
		}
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
