package main

import (
	"math"
	"os"
)

// Which key handler and view are active.
type mode int

const (
	modeNormal mode = iota
	modeSend
	modeNewPane
	modeRename
)

const (
	sideLeft  = "left"
	sideRight = "right"
	sideUp    = "up"
	sideDown  = "down"
)

// Geometry and ID of a single tmux pane.
type paneInfo struct {
	id      string
	command string
	width   int
	height  int
	top     int  // pane top offset within the window
	left    int  // pane left offset within the window
	active  bool // true if this is the tmux-focused pane
}

// A tmux window of the current session.
type windowInfo struct {
	id     string
	index  string
	name   string
	panes  int
	active bool
}

// Rectangle in tmux window coordinates.
type rect struct {
	left   int
	top    int
	width  int
	height int
}

// Where a pane lands relative to a base area.
type placement struct {
	side string
	full bool // span the whole window instead of splitting a single pane
}

// tmux flags shared by split-window and join-pane.
func (p placement) flags() []string {
	var flags []string
	switch p.side {
	case sideLeft:
		flags = []string{"-h", "-b"}
	case sideRight:
		flags = []string{"-h"}
	case sideUp:
		flags = []string{"-v", "-b"}
	case sideDown:
		flags = []string{"-v"}
	}
	if p.full {
		flags = append(flags, "-f")
	}
	return flags
}

func (p placement) label() string {
	if !p.full {
		return sideArrow(p.side) + " nested"
	}
	if p.side == sideLeft || p.side == sideRight {
		return sideArrow(p.side) + " full-height"
	}
	return sideArrow(p.side) + " full-width"
}

func sideArrow(side string) string {
	switch side {
	case sideLeft:
		return "◀"
	case sideRight:
		return "▶"
	case sideUp:
		return "▲"
	default:
		return "▼"
	}
}

// Bubbletea application state.
type model struct {
	mode        mode
	windowID    string
	windowIndex string
	windowName  string
	panes       []paneInfo
	selectedIdx int
	winWidth    int
	winHeight   int
	termWidth   int // popup terminal dimensions for centering
	termHeight  int
	status      string
	isError     bool

	// Send and new-pane state: the window the pane lands in, its panes, and
	// where inside it the pane goes.
	windows         []windowInfo
	targetIdx       int
	targetPanes     []paneInfo
	targetPaneIdx   int
	targetWinWidth  int
	targetWinHeight int
	place           placement

	renameBuf string
}

// newModel builds the initial state by auto-detecting the current tmux window
// and its panes. No arguments are required.
func newModel() model {
	windowID := currentWindowID()
	panes, ww, wh := loadState(windowID)
	index, name := loadWindowLabel(windowID)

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
		windowIndex: index,
		windowName:  name,
		panes:       panes,
		selectedIdx: selectedIdx,
		winWidth:    ww,
		winHeight:   wh,
		place:       placement{side: sideLeft, full: true},
		status:      "ready",
	}
}

// currentWindowID resolves the window this process runs in. Without a target,
// display-message answers with the session's current window, which is not the
// launching pane's window when they differ.
func currentWindowID() string {
	if pane := os.Getenv("TMUX_PANE"); pane != "" {
		if id, err := tmuxOut("display-message", "-p", "-t", pane, "#{window_id}"); err == nil {
			return id
		}
	}
	id, _ := tmuxOut("display-message", "-p", "#{window_id}")
	return id
}

// refresh reloads pane geometry from tmux, keeping the selection on the same
// pane ID (which may have moved in the list after a swap).
func (m *model) refresh() {
	activeID := m.selectedID()
	m.panes, m.winWidth, m.winHeight = loadState(m.windowID)
	m.windowIndex, m.windowName = loadWindowLabel(m.windowID)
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
	if m.selectedIdx < 0 {
		m.selectedIdx = 0
	}
}

// syncNewPaneTarget keeps the new-pane preview on the current window after a
// reload, since that mode splits the window being managed.
func (m *model) syncNewPaneTarget() {
	m.targetPanes = m.panes
	m.targetWinWidth = m.winWidth
	m.targetWinHeight = m.winHeight
	if m.targetPaneIdx >= len(m.targetPanes) {
		m.targetPaneIdx = 0
	}
}

// selectedID returns the tmux pane ID of the currently UI-selected pane.
func (m model) selectedID() string {
	if len(m.panes) == 0 {
		return ""
	}
	return m.panes[m.selectedIdx].id
}

// targetWindow returns the window a send would land in.
func (m model) targetWindow() windowInfo {
	if len(m.windows) == 0 {
		return windowInfo{}
	}
	return m.windows[m.targetIdx]
}

// targetPaneID returns the pane a nested split would divide.
func (m model) targetPaneID() string {
	if len(m.targetPanes) == 0 || m.targetPaneIdx >= len(m.targetPanes) {
		return ""
	}
	return m.targetPanes[m.targetPaneIdx].id
}

// placementBase is the area the incoming pane carves its slice out of: the
// whole window when spanning, otherwise the single target pane.
func (m model) placementBase() rect {
	if m.place.full || len(m.targetPanes) == 0 {
		return rect{width: m.targetWinWidth, height: m.targetWinHeight}
	}
	p := m.targetPanes[m.targetPaneIdx]
	return rect{left: p.left, top: p.top, width: p.width, height: p.height}
}

// enterSendMode loads the sibling windows of the current session and aims at
// the first one. Fails when the session has no other window.
func (m *model) enterSendMode() {
	windows := loadWindows(m.windowID)
	if len(windows) == 0 {
		m.status = "no other window"
		m.isError = true
		return
	}
	m.windows = windows
	m.targetIdx = 0
	m.mode = modeSend
	m.loadTargetWindow()
	m.status = "send " + m.selectedID()
}

// loadTargetWindow pulls the geometry of the aimed-at window for the preview.
func (m *model) loadTargetWindow() {
	m.targetPanes, m.targetWinWidth, m.targetWinHeight = loadState(m.targetWindow().id)
	m.targetPaneIdx = 0
	for i, p := range m.targetPanes {
		if p.active {
			m.targetPaneIdx = i
			break
		}
	}
}

// enterNewPaneMode aims the placement picker at the current window, nesting
// into the selected pane when spanning is off.
func (m *model) enterNewPaneMode() {
	m.mode = modeNewPane
	m.targetPanes = m.panes
	m.targetPaneIdx = m.selectedIdx
	m.targetWinWidth = m.winWidth
	m.targetWinHeight = m.winHeight
	m.status = "new pane"
}

func (m *model) enterRenameMode() {
	name, _ := tmuxOut("display-message", "-p", "-t", m.windowID, "#{window_name}")
	m.renameBuf = name
	m.mode = modeRename
	m.status = "rename window"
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
