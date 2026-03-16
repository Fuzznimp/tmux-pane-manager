package main

import "math"

// Geometry and ID of a single tmux pane.
type paneInfo struct {
	id     string
	width  int
	height int
	top    int  // pane top offset within the window
	left   int  // pane left offset within the window
	active bool // true if this is the tmux-focused pane
}

// Bubbletea application state.
type model struct {
	windowID    string
	panes       []paneInfo
	selectedIdx int
	winWidth    int
	winHeight   int
	termWidth   int // popup terminal dimensions for centering
	termHeight  int
	status      string
	isError     bool
}

// newModel builds the initial state by auto-detecting the current tmux window
// and its panes. No arguments are required.
func newModel() model {
	windowID, _ := tmuxOut("display-message", "-p", "#{window_id}")
	panes, ww, wh := loadState(windowID)

	// Default selection: the pane that is currently active in tmux.
	selectedIdx := 0
	for i, p := range panes {
		if p.active {
			selectedIdx = i
			break
		}
	}

	return model{
		windowID:    windowID,
		panes:       panes,
		selectedIdx: selectedIdx,
		winWidth:    ww,
		winHeight:   wh,
		status:      "ready",
	}
}

// refresh reloads pane geometry from tmux, keeping the selection on the same
// pane ID (which may have moved in the list after a swap).
func (m *model) refresh() {
	activeID := m.selectedID()
	m.panes, m.winWidth, m.winHeight = loadState(m.windowID)
	for i, p := range m.panes {
		if p.id == activeID {
			m.selectedIdx = i
			return
		}
	}
	// Clamp in case the pane disappeared.
	if m.selectedIdx >= len(m.panes) {
		m.selectedIdx = len(m.panes) - 1
	}
}

// selectedID returns the tmux pane ID of the currently UI-selected pane.
func (m model) selectedID() string {
	if len(m.panes) == 0 {
		return ""
	}
	return m.panes[m.selectedIdx].id
}

// adjacentPane finds the closest pane in direction dir ("h", "l", "k", "j")
// relative to the selected pane, using geometric proximity.
func (m model) adjacentPane(dir string) string {
	if len(m.panes) == 0 {
		return ""
	}
	active := m.panes[m.selectedIdx]

	best, bestDist := "", math.MaxInt32
	for _, p := range m.panes {
		if p.id == active.id {
			continue
		}
		var dist int
		var match bool
		switch dir {
		case "h": // pane to the left: separated by one column divider
			if p.left+p.width+1 == active.left {
				dist = iabs(p.top - active.top)
				match = true
			}
		case "l": // pane to the right: separated by one column divider
			if p.left == active.left+active.width+1 {
				dist = iabs(p.top - active.top)
				match = true
			}
		case "k": // pane above: separated by one row divider
			if p.top+p.height+1 == active.top {
				dist = iabs(p.left - active.left)
				match = true
			}
		case "j": // pane below: separated by one row divider
			if p.top == active.top+active.height+1 {
				dist = iabs(p.left - active.left)
				match = true
			}
		}
		if match && dist < bestDist {
			bestDist = dist
			best = p.id
		}
	}
	return best
}

func iabs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
