package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	currentPath string
	entries     []os.DirEntry
	cursor      int
	err         error
}

func initialModel() model {
	cwd, err := os.Getwd()
	if err != nil {
		cwd = "."
	}
	return model{
		currentPath: cwd,
	}
}

func (m model) Init() tea.Cmd {
	return loadDir(m.currentPath)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case dirLoadedMsg:
		m.currentPath = msg.path
		m.entries = msg.entries
		m.cursor = 0
		m.err = nil
		return m, nil

	case errMsg:
		m.err = msg.err
		return m, nil

	case tea.MouseMsg:
		switch msg.Button {
		case tea.MouseButtonWheelUp:
			if m.cursor > 0 {
				m.cursor--
			}
		case tea.MouseButtonWheelDown:
			if m.cursor < len(m.entries)-1 {
				m.cursor++
			}
		case tea.MouseButtonLeft:
			if msg.Action == tea.MouseActionRelease {
				// Header takes 2 lines (path + padding), entries start at line 2
				clicked := msg.Y - 2
				if m.err != nil {
					clicked -= 2
				}
				if clicked >= 0 && clicked < len(m.entries) {
					m.cursor = clicked
					entry := m.entries[m.cursor]
					fullPath := filepath.Join(m.currentPath, entry.Name())
					if entry.IsDir() {
						return m, loadDir(fullPath)
					}
					return m, openFileInTmux(fullPath)
				}
			}
		}

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if m.cursor < len(m.entries)-1 {
				m.cursor++
			}

		case "enter", "l":
			if len(m.entries) == 0 {
				return m, nil
			}
			entry := m.entries[m.cursor]
			fullPath := filepath.Join(m.currentPath, entry.Name())

			if entry.IsDir() {
				return m, loadDir(fullPath)
			}
			// It's a file — open in tmux pane with bat
			return m, openFileInTmux(fullPath)

		case "backspace", "h":
			parent := filepath.Dir(m.currentPath)
			if parent != m.currentPath {
				return m, loadDir(parent)
			}
		}
	}

	return m, nil
}

func (m model) View() string {
	var s string

	// Header
	s += headerStyle.Render(m.currentPath) + "\n"

	// Error
	if m.err != nil {
		s += errStyle.Render(fmt.Sprintf("error: %v", m.err)) + "\n\n"
	}

	// Entries
	if len(m.entries) == 0 {
		s += emptyStyle.Render("  (empty)") + "\n"
	} else {
		for i, entry := range m.entries {
			name := entry.Name()
			if entry.IsDir() {
				name += "/"
			}

			if i == m.cursor {
				s += selectedStyle.Render(fmt.Sprintf(" > %s ", name)) + "\n"
			} else if entry.IsDir() {
				s += fmt.Sprintf("   %s", dirStyle.Render(name)) + "\n"
			} else {
				s += fmt.Sprintf("   %s", fileStyle.Render(name)) + "\n"
			}
		}
	}

	// Footer
	s += footerStyle.Render("j/k navigate  enter/l open  h back  q quit")

	return s
}
