# tmux-pane-manager

tmux-pane-manager is a Bubbletea TUI popup for resizing, swapping and moving tmux panes.

## Usage

I launch it via `cmd+\` in Ghostty, bound to `|` in tmux. It auto-detects the current tmux window and all its panes.

## Controls

- tab: cycle pane selection
- hjkl: resize selected pane ×1 cells
- HJKL: resize selected pane ×5 cell
- alt+hjkl: swap selected pane with adjacent pane
- s: send selected pane to another window
- n: add a pane to the current window
- r: rename the current window
- q: quit

### Send and add

Both share a placement picker with a preview of the resulting layout:

- hjkl: side the pane lands on (left, below, above, right)
- f: toggle full span. On, the pane takes the whole window height (left/right) or width (above/below). Off, it splits a single pane
- p: cycle which pane a non-spanning split divides
- tab or the window index: pick the target window (send only)
- enter: confirm, esc: cancel

A send follows the pane to its new window, so it can be resized right away. Renaming a window turns tmux `automatic-rename` off for it, so the name sticks.
