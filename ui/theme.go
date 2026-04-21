package ui

import (
	"github.com/charmbracelet/lipgloss"
)

type Theme struct {
	Name     string
	Border   lipgloss.TerminalColor
	Title    lipgloss.TerminalColor
	Text     lipgloss.TerminalColor
	Subtext  lipgloss.TerminalColor
	Success  lipgloss.TerminalColor
	Warning  lipgloss.TerminalColor
	Critical lipgloss.TerminalColor
}

var Themes = map[string]Theme{
	"dracula": {
		Name:     "Dracula",
		Border:   lipgloss.Color("62"),  // Purple
		Title:    lipgloss.Color("212"), // Pink
		Text:     lipgloss.Color("231"), // White
		Subtext:  lipgloss.Color("103"), // Grey
		Success:  lipgloss.Color("84"),  // Green
		Warning:  lipgloss.Color("228"), // Yellow
		Critical: lipgloss.Color("197"), // Red
	},
	"catppuccin": {
		Name:     "Catppuccin",
		Border:   lipgloss.Color("111"), // Blue
		Title:    lipgloss.Color("213"), // Pink
		Text:     lipgloss.Color("231"), // White
		Subtext:  lipgloss.Color("145"), // Grey
		Success:  lipgloss.Color("115"), // Green
		Warning:  lipgloss.Color("221"), // Yellow
		Critical: lipgloss.Color("204"), // Red
	},
}

func GetTheme(name string) Theme {
	if t, ok := Themes[name]; ok {
		return t
	}
	return Themes["dracula"]
}

func (t Theme) BoxStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(t.Border).
		Padding(0, 1)
}

func (t Theme) TitleStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(t.Title).
		Bold(true)
}
