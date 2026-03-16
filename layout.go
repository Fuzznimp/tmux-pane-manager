package main

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type cell struct {
	ch     rune
	paneID string // which pane owns this cell (empty = background)
}

// Renders all panes as box-drawing rectangles into a fixed-size grid,
// scaled to fit the actual window dimensions.
func (m model) buildGrid() [gridH][gridW]cell {
	var grid [gridH][gridW]cell
	for y := range grid {
		for x := range grid[y] {
			grid[y][x] = cell{' ', ""}
		}
	}

	if m.winWidth == 0 || m.winHeight == 0 {
		return grid
	}

	scaleX := float64(gridW) / float64(m.winWidth)
	scaleY := float64(gridH) / float64(m.winHeight)

	set := func(y, x int, ch rune, id string) {
		if y >= 0 && y < gridH && x >= 0 && x < gridW {
			grid[y][x] = cell{ch, id}
		}
	}

	for _, p := range m.panes {
		// Scale pane coordinates into grid space.
		x1 := int(float64(p.left) * scaleX)
		y1 := int(float64(p.top) * scaleY)
		x2 := imin(int(float64(p.left+p.width)*scaleX), gridW-1)
		y2 := imin(int(float64(p.top+p.height)*scaleY), gridH-1)

		// Draw box borders.
		for x := x1; x <= x2; x++ {
			set(y1, x, '─', p.id)
			set(y2, x, '─', p.id)
		}
		for y := y1; y <= y2; y++ {
			set(y, x1, '│', p.id)
			set(y, x2, '│', p.id)
		}
		set(y1, x1, '┌', p.id)
		set(y1, x2, '┐', p.id)
		set(y2, x1, '└', p.id)
		set(y2, x2, '┘', p.id)

		label := p.id
		midX := (x1+x2)/2 - len(label)/2
		midY := (y1 + y2) / 2
		for i, ch := range label {
			set(midY, midX+i, ch, p.id)
		}
	}
	return grid
}

// Converts the grid to a coloured string for display.
func (m model) renderLayout() string {
	grid := m.buildGrid()
	selectedID := m.selectedID()
	var sb strings.Builder
	for _, row := range grid {
		for _, c := range row {
			var color lipgloss.Color
			switch {
			case c.paneID == selectedID:
				color = colorPaneActive
			case c.paneID != "":
				color = colorPaneInactive
			}
			if color != "" {
				sb.WriteString(lipgloss.NewStyle().Foreground(color).Render(string(c.ch)))
			} else {
				sb.WriteRune(c.ch)
			}
		}
		sb.WriteRune('\n')
	}
	return strings.TrimRight(sb.String(), "\n")
}

func imin(a, b int) int {
	if a < b {
		return a
	}
	return b
}
