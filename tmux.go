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
		"-F", "#{pane_id} #{pane_width} #{pane_height} #{pane_top} #{pane_left} #{pane_active} #{pane_current_command}")
	if err != nil {
		return nil, 0, 0
	}

	var panes []paneInfo
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 7 {
			continue
		}
		w, _ := strconv.Atoi(f[1])
		h, _ := strconv.Atoi(f[2])
		t, _ := strconv.Atoi(f[3])
		l, _ := strconv.Atoi(f[4])
		panes = append(panes, paneInfo{
			id: f[0], width: w, height: h, top: t, left: l,
			active: f[5] == "1", command: f[6],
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

// Index and name of a window, for the status line.
func loadWindowLabel(windowID string) (string, string) {
	out, err := tmuxOut("display-message", "-p", "-t", windowID, "#{window_index}\t#{window_name}")
	if err != nil {
		return "", ""
	}
	f := strings.SplitN(out, "\t", 2)
	if len(f) < 2 {
		return "", ""
	}
	return f[0], f[1]
}

// Lists the windows of the session owning currentWindowID, excluding that
// window itself: a send always targets another tab.
func loadWindows(currentWindowID string) []windowInfo {
	session, err := tmuxOut("display-message", "-p", "-t", currentWindowID, "#{session_id}")
	if err != nil {
		return nil
	}
	// Tab separated: window names contain spaces.
	out, err := tmuxOut("list-windows", "-t", session,
		"-F", "#{window_id}\t#{window_index}\t#{window_name}\t#{window_panes}\t#{window_active}")
	if err != nil {
		return nil
	}

	var windows []windowInfo
	for _, line := range strings.Split(out, "\n") {
		f := strings.Split(line, "\t")
		if len(f) < 5 || f[0] == currentWindowID {
			continue
		}
		panes, _ := strconv.Atoi(f[3])
		windows = append(windows, windowInfo{
			id: f[0], index: f[1], name: f[2], panes: panes, active: f[4] == "1",
		})
	}
	return windows
}

// Moves paneID into the target window. dst is a window ID when spanning the
// whole window, otherwise the pane ID to split.
func sendPane(paneID, dst string, place placement) error {
	args := append([]string{"join-pane"}, place.flags()...)
	args = append(args, "-s", paneID, "-t", dst)
	return tmuxRun(args...)
}

// Creates a pane next to dst, inheriting cwd, and returns its pane ID.
func splitPane(dst, cwd string, place placement) (string, error) {
	args := append([]string{"split-window"}, place.flags()...)
	args = append(args, "-P", "-F", "#{pane_id}", "-t", dst)
	if cwd != "" {
		args = append(args, "-c", cwd)
	}
	return tmuxOut(args...)
}
