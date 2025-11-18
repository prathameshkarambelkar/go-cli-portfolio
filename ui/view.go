package ui

import (
	"fmt"
	"strings"
)

func (m Model) View() string {
	if m.Quitting {
		return "Thanks for visiting! Bye.\n"
	}

	header := HeaderStyle.Render(m.Resume.Name + " | " + m.Resume.Title)
	
	var content string
	if m.CurrentView == HomeView {
		content = m.renderHome()
	} else {
		content = m.Viewport.View()
	}

	footer := MutedStyle.Render("\nPress 'q' to quit, 'esc' to go back")

	return AppStyle.Render(fmt.Sprintf("%s\n%s\n%s", header, content, footer))
}

func (m Model) renderHome() string {
	asciiArt := `
  ____            _   _                              _     
 |  _ \ _ __ __ _| |_| |__   __ _ _ __ ___   ___ ___| |__  
 | |_) | '__/ _' | __| '_ \ / _' | '_ ' _ \ / _ \/ __| '_ \ 
 |  __/| | | (_| | |_| | | | (_| | | | | | |  __/\__ \ | | |
 |_|   |_|  \__,_|\__|_| |_|\__,_|_| |_| |_|\___||___/_| |_|
                                                            
`
	s := HeaderStyle.Render(asciiArt) + "\n\n"
	s += TitleStyle.Render("Welcome to my Portfolio") + "\n\n"
	s += m.Resume.Intro + "\n\n"
	s += TitleStyle.Render("Menu") + "\n"

	for i, item := range m.MenuItems {
		cursor := " "
		style := ItemStyle
		if m.Cursor == i {
			cursor = ">"
			style = SelectedItemStyle
		}
		s += style.Render(fmt.Sprintf("%s %s", cursor, item)) + "\n"
	}
	return s
}

func (m Model) renderContent() string {
	switch m.CurrentView {
	case ExperienceView:
		return m.renderExperience()
	case ProjectsView:
		return m.renderProjects()
	case SkillsView:
		return m.renderSkills()
	case EducationView:
		return m.renderEducation()
	case ContactView:
		return m.renderContact()
	default:
		return ""
	}
}

func (m Model) renderExperience() string {
	s := TitleStyle.Render("Experience") + "\n\n"
	for _, exp := range m.Resume.Experience {
		s += fmt.Sprintf("%s @ %s\n", SelectedItemStyle.Render(exp.Role), exp.Company)
		s += MutedStyle.Render(exp.Duration) + "\n"
		for _, detail := range exp.Details {
			s += DetailStyle.Render("• "+detail) + "\n"
		}
		s += "\n"
	}
	return s
}

func (m Model) renderProjects() string {
	s := TitleStyle.Render("Projects") + "\n\n"
	for _, proj := range m.Resume.Projects {
		s += SelectedItemStyle.Render(proj.Name) + "\n"
		s += MutedStyle.Render(proj.TechStack) + "\n"
		for _, desc := range proj.Description {
			s += DetailStyle.Render("• "+desc) + "\n"
		}
		s += "\n"
	}
	return s
}

func (m Model) renderSkills() string {
	s := TitleStyle.Render("Skills") + "\n\n"
	
	s += SelectedItemStyle.Render("Languages") + "\n"
	s += DetailStyle.Render(strings.Join(m.Resume.Skills.Languages, " • ")) + "\n\n"

	s += SelectedItemStyle.Render("Technologies") + "\n"
	// Simple wrapping or just listing them
	s += DetailStyle.Render(strings.Join(m.Resume.Skills.Technologies, " • ")) + "\n\n"

	s += SelectedItemStyle.Render("Other") + "\n"
	s += DetailStyle.Render(strings.Join(m.Resume.Skills.Other, " • ")) + "\n"

	return s
}

func (m Model) renderEducation() string {
	s := TitleStyle.Render("Education") + "\n\n"
	for _, edu := range m.Resume.Education {
		s += SelectedItemStyle.Render(edu.Degree) + "\n"
		s += fmt.Sprintf("%s | %s\n", edu.Institution, edu.Location)
		s += MutedStyle.Render(edu.Year) + "\n"
		s += DetailStyle.Render(edu.Score) + "\n\n"
	}
	
	s += TitleStyle.Render("Achievements") + "\n\n"
	for _, ach := range m.Resume.Achievements {
		s += DetailStyle.Render("• "+ach) + "\n"
	}
	return s
}

func (m Model) renderContact() string {
	s := TitleStyle.Render("Contact & Links") + "\n\n"
	for _, link := range m.Resume.Links {
		s += fmt.Sprintf("%s: %s\n", SelectedItemStyle.Render(link.Title), link.Url)
	}
	return s
}
