package internal

import "github.com/charmbracelet/lipgloss"

type Styles struct {
	Title lipgloss.Style
	Dim   lipgloss.Style
	Faint lipgloss.Style
	Info  lipgloss.Style
	Warn  lipgloss.Style
	Err   lipgloss.Style
	Debug lipgloss.Style
	OK    lipgloss.Style
}

func NewStyles(noColor bool) Styles {
	if noColor {
		plain := lipgloss.NewStyle()
		return Styles{
			Title: plain, Dim: plain, Faint: plain, Info: plain,
			Warn: plain, Err: plain, Debug: plain, OK: plain,
		}
	}
	return Styles{
		Title: lipgloss.NewStyle().Bold(true),
		Dim:   lipgloss.NewStyle().Foreground(lipgloss.Color("240")),
		Faint: lipgloss.NewStyle().Foreground(lipgloss.Color("244")),
		Info:  lipgloss.NewStyle().Foreground(lipgloss.Color("39")),
		Warn:  lipgloss.NewStyle().Foreground(lipgloss.Color("214")),
		Err:   lipgloss.NewStyle().Foreground(lipgloss.Color("204")),
		Debug: lipgloss.NewStyle().Foreground(lipgloss.Color("245")),
		OK:    lipgloss.NewStyle().Foreground(lipgloss.Color("42")),
	}
}
