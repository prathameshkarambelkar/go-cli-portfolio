package ui

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.WindowWidth = msg.Width
		m.WindowHeight = msg.Height
		m.Viewport.Width = msg.Width
		m.Viewport.Height = msg.Height - 10 // Reserve space for header/footer
		// Re-render content on resize if needed
		m.Viewport.SetContent(m.renderContent())

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.Quitting = true
			return m, tea.Quit

		case "up", "k":
			if m.CurrentView == HomeView {
				if m.Cursor > 0 {
					m.Cursor--
				}
			} else {
				m.Viewport.LineUp(1)
			}

		case "down", "j":
			if m.CurrentView == HomeView {
				if m.Cursor < len(m.MenuItems)-1 {
					m.Cursor++
				}
			} else {
				m.Viewport.LineDown(1)
			}

		case "enter", " ":
			if m.CurrentView == HomeView {
				selected := m.MenuItems[m.Cursor]
				switch selected {
				case "Home":
					m.CurrentView = HomeView
				case "Experience":
					m.CurrentView = ExperienceView
				case "Projects":
					m.CurrentView = ProjectsView
				case "Skills":
					m.CurrentView = SkillsView
				case "Education":
					m.CurrentView = EducationView
				case "Contact":
					m.CurrentView = ContactView
				case "Quit":
					m.Quitting = true
					return m, tea.Quit
				}
				// Reset viewport position when switching views
				m.Viewport.GotoTop()
				m.Viewport.SetContent(m.renderContent())
			}

		case "esc", "backspace":
			if m.CurrentView != HomeView {
				m.CurrentView = HomeView
			}
		}
	}

	// Handle viewport updates if we are not in HomeView (or if we want scrolling in home view too, but usually home is a menu)
	// Actually, the menu might not need viewport, but the content views do.
	if m.CurrentView != HomeView {
		m.Viewport, cmd = m.Viewport.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}
