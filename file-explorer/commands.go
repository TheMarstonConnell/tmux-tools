package main

import (
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// loadDir reads the contents of a directory and returns a message with the entries.
// Entries are sorted: directories first, then files, both alphabetically.
func loadDir(path string) tea.Cmd {
	return func() tea.Msg {
		entries, err := os.ReadDir(path)
		if err != nil {
			return errMsg{err: err}
		}

		// Filter out hidden files
		var visible []os.DirEntry
		for _, e := range entries {
			if e.Name()[0] != '.' {
				visible = append(visible, e)
			}
		}

		// Sort: directories first, then files, alphabetically within each group
		sort.Slice(visible, func(i, j int) bool {
			iDir := visible[i].IsDir()
			jDir := visible[j].IsDir()
			if iDir != jDir {
				return iDir
			}
			return visible[i].Name() < visible[j].Name()
		})

		return dirLoadedMsg{path: path, entries: visible}
	}
}

// currentPaneID returns the pane ID of the pane running this process.
func currentPaneID() string {
	out, _ := exec.Command("tmux", "display-message", "-p", "#{pane_id}").Output()
	return strings.TrimSpace(string(out))
}

// largestPane finds the pane with the most area in the current window,
// excluding the pane running the file explorer itself.
func largestPane(excludeID string) (string, error) {
	out, err := exec.Command("tmux", "list-panes", "-F", "#{pane_id} #{pane_width} #{pane_height}").Output()
	if err != nil {
		return "", fmt.Errorf("failed to list panes: %w", err)
	}

	var bestID string
	var bestArea int

	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 3 {
			continue
		}
		id := fields[0]
		if id == excludeID {
			continue
		}
		w, err1 := strconv.Atoi(fields[1])
		h, err2 := strconv.Atoi(fields[2])
		if err1 != nil || err2 != nil {
			continue
		}
		area := w * h
		if area > bestArea {
			bestArea = area
			bestID = id
		}
	}

	// If every pane was excluded (only one pane exists), fall back to self
	if bestID == "" {
		if excludeID != "" {
			return excludeID, nil
		}
		return "", fmt.Errorf("no panes found")
	}
	return bestID, nil
}

// shellEscape escapes a string for safe use inside single quotes in a shell command.
func shellEscape(s string) string {
	return strings.ReplaceAll(s, "'", "'\"'\"'")
}

// splitDirection decides whether to split horizontally (-h) or vertically (-v)
// based on the target pane's dimensions. Picks whichever split produces a
// more square result.
func splitDirection(target string) (flag string, newWidth string) {
	wOut, _ := exec.Command("tmux", "display-message", "-t", target, "-p", "#{pane_width}").Output()
	hOut, _ := exec.Command("tmux", "display-message", "-t", target, "-p", "#{pane_height}").Output()

	w, _ := strconv.Atoi(strings.TrimSpace(string(wOut)))
	h, _ := strconv.Atoi(strings.TrimSpace(string(hOut)))
	if w == 0 {
		w = 80
	}
	if h == 0 {
		h = 24
	}

	// Terminal cells are roughly twice as tall as wide, so multiply height
	// by 2 to compare in comparable units.
	if w >= h*2 {
		// Pane is wider than tall — split horizontally (side by side)
		return "-h", strconv.Itoa(w / 2)
	}
	// Pane is taller than wide — split vertically (stacked)
	return "-v", strconv.Itoa(w)
}

// openFileInTmux opens a file in a new tmux pane using bat.
// It finds the largest pane (excluding the file explorer) and splits that one.
// Chooses horizontal or vertical split to keep panes as square as possible.
func openFileInTmux(filepath string) tea.Cmd {
	return func() tea.Msg {
		self := currentPaneID()
		target, err := largestPane(self)
		if err != nil {
			return errMsg{err: fmt.Errorf("failed to find target pane: %w", err)}
		}

		flag, paneWidth := splitDirection(target)

		escaped := shellEscape(filepath)
		batCmd := fmt.Sprintf(`BAT_PAGER="less -R --mouse" bat --color=always --style=numbers,changes --paging=always --wrap=character --terminal-width=%s '%s'`,
			paneWidth, escaped)

		out, err := exec.Command("tmux", "split-window", flag, "-t", target,
			"-P", "-F", "#{pane_id}", "sh", "-c", batCmd).Output()
		if err != nil {
			return errMsg{err: fmt.Errorf("failed to open tmux pane: %w", err)}
		}
		newPane := strings.TrimSpace(string(out))
		exec.Command("tmux", "select-pane", "-t", newPane).Run()
		return nil
	}
}
