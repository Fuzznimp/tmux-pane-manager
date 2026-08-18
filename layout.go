package main

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type cell struct {
	ch     rune
	paneID string // which pane owns this cell (empty = background)
}

// Owner ID of the preview box standing in for the pane about to land.
// Real tmux pane IDs start with "%", so this cannot collide.
const ghostID = "ghost"

func setCell(grid *[gridH][gridW]cell, y, x int, ch rune, id string) {
	if y >= 0 && y < gridH && x >= 0 && x < gridW {
		grid[y][x] = cell{ch, id}
	}
}

// Draws one rectangle as a box-drawing frame with a centered label, scaling
// window coordinates into grid space.
func drawBox(grid *[gridH][gridW]cell, r rect, scaleX, scaleY float64, id, label string) {
	x1 := int(float64(r.left) * scaleX)
	y1 := int(float64(r.top) * scaleY)
	x2 := imin(int(float64(r.left+r.width)*scaleX), gridW-1)
	y2 := imin(int(float64(r.top+r.height)*scaleY), gridH-1)

	for x := x1; x <= x2; x++ {
		setCell(grid, y1, x, '─', id)
		setCell(grid, y2, x, '─', id)
	}
	for y := y1; y <= y2; y++ {
		setCell(grid, y, x1, '│', id)
		setCell(grid, y, x2, '│', id)
	}
	setCell(grid, y1, x1, '┌', id)
	setCell(grid, y1, x2, '┐', id)
	setCell(grid, y2, x1, '└', id)
	setCell(grid, y2, x2, '┘', id)

	midX := (x1+x2)/2 - len(label)/2
	midY := (y1 + y2) / 2
	for i, ch := range label {
		setCell(grid, midY, midX+i, ch, id)
	}
}

// Renders all panes as box-drawing rectangles into a fixed-size grid,
// scaled to fit the actual window dimensions. The ghost box, when given,
// is drawn last so it sits on top.
func buildGrid(panes []paneInfo, winW, winH int, ghost *rect, ghostLabel string) [gridH][gridW]cell {
	var grid [gridH][gridW]cell
	for y := range grid {
		for x := range grid[y] {
			grid[y][x] = cell{' ', ""}
		}
	}

	if winW == 0 || winH == 0 {
		return grid
	}

	scaleX := float64(gridW) / float64(winW)
	scaleY := float64(gridH) / float64(winH)

	for _, p := range panes {
		drawBox(&grid, rect{left: p.left, top: p.top, width: p.width, height: p.height},
			scaleX, scaleY, p.id, p.id)
	}
	if ghost != nil {
		drawBox(&grid, *ghost, scaleX, scaleY, ghostID, ghostLabel)
	}
	return grid
}

// Converts the grid to a coloured string for display.
func renderLayout(panes []paneInfo, winW, winH int, selectedID string, ghost *rect, ghostLabel string) string {
	grid := buildGrid(panes, winW, winH, ghost, ghostLabel)
	var sb strings.Builder
	for _, row := range grid {
		for _, c := range row {
			var color lipgloss.Color
			switch {
			case c.paneID == ghostID:
				color = colorGhost
			case c.paneID != "" && c.paneID == selectedID:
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

// Slice of base that the incoming pane occupies, one third of the base along
// the split axis.
func placementRect(base rect, side string) rect {
	switch side {
	case sideLeft:
		return rect{left: base.left, top: base.top, width: base.width / 3, height: base.height}
	case sideRight:
		w := base.width / 3
		return rect{left: base.left + base.width - w, top: base.top, width: w, height: base.height}
	case sideUp:
		return rect{left: base.left, top: base.top, width: base.width, height: base.height / 3}
	default:
		h := base.height / 3
		return rect{left: base.left, top: base.top + base.height - h, width: base.width, height: h}
	}
}

// What is left of base once the incoming pane takes its slice.
func complementRect(base, ghost rect, side string) rect {
	switch side {
	case sideLeft:
		return rect{left: base.left + ghost.width, top: base.top, width: base.width - ghost.width, height: base.height}
	case sideRight:
		return rect{left: base.left, top: base.top, width: base.width - ghost.width, height: base.height}
	case sideUp:
		return rect{left: base.left, top: base.top + ghost.height, width: base.width, height: base.height - ghost.height}
	default:
		return rect{left: base.left, top: base.top, width: base.width, height: base.height - ghost.height}
	}
}

// Linearly rescales r from the from area into the to area.
func mapRect(r, from, to rect) rect {
	if from.width == 0 || from.height == 0 {
		return r
	}
	scaleX := float64(to.width) / float64(from.width)
	scaleY := float64(to.height) / float64(from.height)
	return rect{
		left:   to.left + int(float64(r.left-from.left)*scaleX),
		top:    to.top + int(float64(r.top-from.top)*scaleY),
		width:  int(float64(r.width) * scaleX),
		height: int(float64(r.height) * scaleY),
	}
}

// Shrinks the panes sitting inside base into the area the incoming pane leaves
// them, so the preview shows the resulting layout rather than an overlap.
func squeezePanes(panes []paneInfo, base, comp rect) []paneInfo {
	squeezed := make([]paneInfo, 0, len(panes))
	for _, p := range panes {
		r := rect{left: p.left, top: p.top, width: p.width, height: p.height}
		if rectContains(base, r) {
			r = mapRect(r, base, comp)
		}
		p.left, p.top, p.width, p.height = r.left, r.top, r.width, r.height
		squeezed = append(squeezed, p)
	}
	return squeezed
}

func rectContains(outer, inner rect) bool {
	return inner.left >= outer.left && inner.top >= outer.top &&
		inner.left+inner.width <= outer.left+outer.width &&
		inner.top+inner.height <= outer.top+outer.height
}

func imin(a, b int) int {
	if a < b {
		return a
	}
	return b
}
