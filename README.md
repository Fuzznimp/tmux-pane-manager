# tmux-pane-manager

tmux-pane-manager is a Bubbletea TUI popup for resizing and swapping tmux panes.

## Usage

I launch it via `cmd+\` in Ghostty, bound to `|` in tmux. It auto-detects the current tmux window and all its panes.

## Controls

- tab: cycle pane selection
- hjkl: resize selected pane ×1 cells
- HJKL: resize selected pane ×5 cell
- alt+hjkl: swap selected pane with adjacent pane
- q: quit
