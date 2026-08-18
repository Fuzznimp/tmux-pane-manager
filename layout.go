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

// One rectangle of the preview: the area it covers, who owns its cells, the
// lines written inside it, and whether it wears the selected border.
type box struct {
	area   rect
	id     string
	labels []string
	heavy  bool
}

// Frame runes, thin then heavy: horizontal, vertical, then the four corners
// clockwise from top left.
var (
	thinFrame  = []rune{'─', '│', '┌', '┐', '┘', '└'}
	heavyFrame = []rune{'━', '┃', '┏', '┓', '┛', '┗'}
)

// What to draw and how big to draw it. The grid dimensions come from the popup
// size, so the preview fills whatever tmux gives the popup.
type layoutSpec struct {
	panes      []paneInfo
	winWidth   int
	winHeight  int
	gridWidth  int
	gridHeight int
	selectedID string
	ghost      *rect
	ghostLabel string
}

func setCell(grid [][]cell, y, x int, ch rune, id string) {
	if y >= 0 && y < len(grid) && x >= 0 && x < len(grid[y]) {
		grid[y][x] = cell{ch, id}
	}
}

// Draws one box as a frame with its labels stacked in the middle, scaling
// window coordinates into grid space.
func drawBox(grid [][]cell, b box, scaleX, scaleY float64) {
	x1 := int(float64(b.area.left) * scaleX)
	y1 := int(float64(b.area.top) * scaleY)
	x2 := imin(int(float64(b.area.left+b.area.width)*scaleX), len(grid[0])-1)
	y2 := imin(int(float64(b.area.top+b.area.height)*scaleY), len(grid)-1)

	frame := thinFrame
	if b.heavy {
		frame = heavyFrame
	}

	for x := x1; x <= x2; x++ {
		setCell(grid, y1, x, frame[0], b.id)
		setCell(grid, y2, x, frame[0], b.id)
	}
	for y := y1; y <= y2; y++ {
		setCell(grid, y, x1, frame[1], b.id)
		setCell(grid, y, x2, frame[1], b.id)
	}
	setCell(grid, y1, x1, frame[2], b.id)
	setCell(grid, y1, x2, frame[3], b.id)
	setCell(grid, y2, x2, frame[4], b.id)
	setCell(grid, y2, x1, frame[5], b.id)

	drawLabels(grid, b, x1, y1, x2, y2)
}

// Writes the labels that fit between the frame rows, centered.
func drawLabels(grid [][]cell, b box, x1, y1, x2, y2 int) {
	interiorW := x2 - x1 - 1
	interiorH := y2 - y1 - 1
	if interiorW <= 0 || interiorH <= 0 {
		return
	}

	labels := b.labels
	if len(labels) > interiorH {
		labels = labels[:interiorH]
	}
	top := (y1+y2)/2 - (len(labels)-1)/2

	for i, label := range labels {
		runes := []rune(label)
		if len(runes) > interiorW {
			runes = runes[:interiorW]
		}
		x := (x1+x2)/2 - len(runes)/2
		for j, ch := range runes {
			setCell(grid, top+i, x+j, ch, b.id)
		}
	}
}

// Only the tmux-focused pane is labelled, with a marker. Everything else about
// the selected pane is in the status line.
func paneLabels(p paneInfo) []string {
	if p.active {
		return []string{"•"}
	}
	return nil
}

// Renders all panes as box-drawing rectangles into a grid of the requested
// size, scaled to fit the actual window dimensions. The ghost box, when given,
// is drawn last so it sits on top.
func buildGrid(spec layoutSpec) [][]cell {
	grid := make([][]cell, spec.gridHeight)
	for y := range grid {
		grid[y] = make([]cell, spec.gridWidth)
		for x := range grid[y] {
			grid[y][x] = cell{' ', ""}
		}
	}

	if spec.winWidth == 0 || spec.winHeight == 0 || spec.gridWidth == 0 || spec.gridHeight == 0 {
		return grid
	}

	scaleX := float64(spec.gridWidth) / float64(spec.winWidth)
	scaleY := float64(spec.gridHeight) / float64(spec.winHeight)

	for _, p := range spec.panes {
		drawBox(grid, box{
			area:   rect{left: p.left, top: p.top, width: p.width, height: p.height},
			id:     p.id,
			labels: paneLabels(p),
			heavy:  p.id == spec.selectedID,
		}, scaleX, scaleY)
	}
	if spec.ghost != nil {
		drawBox(grid, box{area: *spec.ghost, id: ghostID, labels: []string{spec.ghostLabel}}, scaleX, scaleY)
	}
	return grid
}

// Converts the grid to a coloured string for display.
func renderLayout(spec layoutSpec) string {
	grid := buildGrid(spec)
	var sb strings.Builder
	for _, row := range grid {
		for _, c := range row {
			var color lipgloss.Color
			switch {
			case c.paneID == ghostID:
				color = colorGhost
			case c.paneID != "" && c.paneID == spec.selectedID:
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

func imax(a, b int) int {
	if a > b {
		return a
	}
	return b
}
