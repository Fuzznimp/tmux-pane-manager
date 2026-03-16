package main

import (
	"os/exec"
	"strconv"
	"strings"
)

// Runs a tmux command, discarding output.
func tmuxRun(args ...string) error {
	return exec.Command("tmux", args...).Run()
}

// Runs a tmux command and returns its trimmed stdout.
func tmuxOut(args ...string) (string, error) {
	out, err := exec.Command("tmux", args...).Output()
	return strings.TrimSpace(string(out)), err
}

// Queries tmux for all pane geometry in the given window and
// returns the pane list plus the window dimensions.
func loadState(windowID string) ([]paneInfo, int, int) {
	out, err := tmuxOut("list-panes", "-t", windowID,
		"-F", "#{pane_id} #{pane_width} #{pane_height} #{pane_top} #{pane_left} #{pane_active}")
	if err != nil {
		return nil, 0, 0
	}

	var panes []paneInfo
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 6 {
			continue
		}
		w, _ := strconv.Atoi(f[1])
		h, _ := strconv.Atoi(f[2])
		t, _ := strconv.Atoi(f[3])
		l, _ := strconv.Atoi(f[4])
		panes = append(panes, paneInfo{
			id: f[0], width: w, height: h, top: t, left: l, active: f[5] == "1",
		})
	}

	// Get the window's total dimensions for the layout preview.
	dim, _ := tmuxOut("display-message", "-p", "-t", windowID, "#{window_width} #{window_height}")
	parts := strings.Fields(dim)
	var ww, wh int
	if len(parts) == 2 {
		ww, _ = strconv.Atoi(parts[0])
		wh, _ = strconv.Atoi(parts[1])
	}
	return panes, ww, wh
}
