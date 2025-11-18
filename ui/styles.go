package ui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	PrimaryColor   = lipgloss.Color("#7D56F4") // Purple-ish
	SecondaryColor = lipgloss.Color("#04B575") // Green-ish
	TextColor      = lipgloss.Color("#FAFAFA")
	MutedColor     = lipgloss.Color("#626262")
	HighlightColor = lipgloss.Color("#FF79C6") // Pink

	// Styles
	AppStyle = lipgloss.NewStyle().Margin(1, 2)

	HeaderStyle = lipgloss.NewStyle().
			Foreground(PrimaryColor).
			Bold(true).
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(PrimaryColor).
			Padding(1, 2).
			MarginBottom(1)

	TitleStyle = lipgloss.NewStyle().
			Foreground(SecondaryColor).
			Bold(true).
			MarginTop(1).
			MarginBottom(1)

	ItemStyle = lipgloss.NewStyle().
			PaddingLeft(2)

	SelectedItemStyle = lipgloss.NewStyle().
				PaddingLeft(2).
				Foreground(HighlightColor).
				Bold(true)

	DetailStyle = lipgloss.NewStyle().
			MarginLeft(2)

	MutedStyle = lipgloss.NewStyle().
			Foreground(MutedColor)
)
