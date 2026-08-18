package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.termWidth = msg.Width
		m.termHeight = msg.Height
		return m, nil
	case tea.KeyMsg:
		m.isError = false

		var cmd tea.Cmd
		switch m.mode {
		case modeSend:
			m.handleSendKey(msg.String())
		case modeNewPane:
			m.handleNewPaneKey(msg.String())
		case modeRename:
			m.handleRenameKey(msg)
		default:
			cmd = m.handleNormalKey(msg.String())
		}

		// Reload geometry after every action so the layout preview stays
		// current. Skipped while typing a name: nothing changes per keystroke.
		if m.mode != modeRename {
			m.refresh()
			if m.mode == modeNewPane {
				m.syncNewPaneTarget()
			}
		}
		return m, cmd
	}
	return m, nil
}

func (m *model) handleNormalKey(key string) tea.Cmd {
	switch key {
	case "q", "esc", "ctrl+c":
		return tea.Quit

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

	case "s":
		m.enterSendMode()
	case "n":
		m.enterNewPaneMode()
	case "r":
		m.enterRenameMode()
	}
	return nil
}

func (m *model) handleSendKey(key string) {
	switch key {
	case "esc", "q", "ctrl+c":
		m.mode = modeNormal
		m.status = "cancelled"
	case "tab":
		m.targetIdx = (m.targetIdx + 1) % len(m.windows)
		m.loadTargetWindow()
	case "shift+tab":
		m.targetIdx = (m.targetIdx - 1 + len(m.windows)) % len(m.windows)
		m.loadTargetWindow()
	case "enter":
		m.doSend()
	default:
		// Digits aim at a window by its tmux index, matching the status line.
		for i, w := range m.windows {
			if w.index == key {
				m.targetIdx = i
				m.loadTargetWindow()
				return
			}
		}
		m.handlePlacementKey(key)
	}
}

func (m *model) handleNewPaneKey(key string) {
	switch key {
	case "esc", "q", "ctrl+c":
		m.mode = modeNormal
		m.status = "cancelled"
	case "enter":
		m.doNewPane()
	default:
		m.handlePlacementKey(key)
	}
}

// Shared placement keys of send and new-pane mode.
func (m *model) handlePlacementKey(key string) {
	switch key {
	case "h":
		m.place.side = sideLeft
	case "l":
		m.place.side = sideRight
	case "k":
		m.place.side = sideUp
	case "j":
		m.place.side = sideDown
	case "f":
		m.place.full = !m.place.full
	case "p":
		if len(m.targetPanes) > 0 {
			m.targetPaneIdx = (m.targetPaneIdx + 1) % len(m.targetPanes)
		}
	}
}

func (m *model) handleRenameKey(msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyEsc, tea.KeyCtrlC:
		m.mode = modeNormal
		m.status = "cancelled"
	case tea.KeyEnter:
		m.doRename()
	case tea.KeyBackspace:
		runes := []rune(m.renameBuf)
		if len(runes) > 0 {
			m.renameBuf = string(runes[:len(runes)-1])
		}
	case tea.KeyCtrlU:
		m.renameBuf = ""
	case tea.KeySpace:
		m.renameBuf += " "
	case tea.KeyRunes:
		m.renameBuf += string(msg.Runes)
	}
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

// Moves the selected pane into the aimed-at window, then follows it there so
// it can be resized right away. Following also covers the source window being
// destroyed when its last pane leaves.
func (m *model) doSend() {
	target := m.targetWindow()
	if target.id == "" {
		m.status = "no target window"
		m.isError = true
		return
	}

	dst := target.id
	if !m.place.full {
		dst = m.targetPaneID()
	}
	moved := m.selectedID()
	if err := sendPane(moved, dst, m.place); err != nil {
		m.status = fmt.Sprintf("send failed: %v", err)
		m.isError = true
		return
	}

	tmuxRun("select-window", "-t", target.id)
	tmuxRun("select-pane", "-t", moved)
	m.windowID = target.id
	m.mode = modeNormal
	m.status = fmt.Sprintf("sent %s -> %s:%s %s", moved, target.index, target.name, m.place.label())
}

func (m *model) doNewPane() {
	dst := m.windowID
	if !m.place.full {
		dst = m.targetPaneID()
	}
	cwd, _ := tmuxOut("display-message", "-p", "-t", m.selectedID(), "#{pane_current_path}")

	created, err := splitPane(dst, cwd, m.place)
	if err != nil {
		m.status = fmt.Sprintf("split failed: %v", err)
		m.isError = true
		return
	}

	m.mode = modeNormal
	m.status = fmt.Sprintf("new pane %s %s", created, m.place.label())
	// refresh keeps the selection on the pane ID it finds, so aim it at the
	// pane that was just created.
	m.panes = append(m.panes, paneInfo{id: created})
	m.selectedIdx = len(m.panes) - 1
}

func (m *model) doRename() {
	name := strings.TrimSpace(m.renameBuf)
	if name == "" {
		m.status = "name empty"
		m.isError = true
		return
	}
	if err := tmuxRun("rename-window", "-t", m.windowID, name); err != nil {
		m.status = fmt.Sprintf("rename failed: %v", err)
		m.isError = true
		return
	}
	m.mode = modeNormal
	m.status = "renamed " + name
}
