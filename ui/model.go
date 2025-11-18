package ui

import (
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/prathameshkarambelkar/cli-portfolio/data"
)

type View int

const (
	HomeView View = iota
	ExperienceView
	ProjectsView
	SkillsView
	EducationView
	ContactView
)

type Model struct {
	Resume       data.Resume
	CurrentView  View
	Cursor       int
	MenuItems    []string
	Viewport     viewport.Model
	WindowWidth  int
	WindowHeight int
	Quitting     bool
}

func NewModel() Model {
	resume := data.GetResume()
	return Model{
		Resume:      resume,
		CurrentView: HomeView,
		Cursor:      0,
		MenuItems: []string{
			"Home",
			"Experience",
			"Projects",
			"Skills",
			"Education",
			"Contact",
			"Quit",
		},
		Viewport: viewport.New(0, 0),
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}
