package theme

import (
	huh "github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

// MyTheme returns a *huh.Theme carrying the family look.
func MyTheme() *huh.Theme {
	t := huh.ThemeBase()

	// Title & description
	t.Focused.Title = t.Focused.Title.Foreground(lipgloss.Color("#33658A")).Bold(true)
	t.Focused.Description = t.Focused.Description.Foreground(lipgloss.Color("#86BBD8"))

	// Group header
	t.Group.Title = t.Group.Title.Foreground(lipgloss.Color("#06969a"))

	// Rounded border around the focused group
	t.Focused.Base = t.Focused.Base.
		BorderForeground(lipgloss.Color("#86BBD8")).
		BorderStyle(lipgloss.RoundedBorder()).
		Padding(1, 2)

	// Selected option in lists
	t.Focused.SelectedOption = t.Focused.SelectedOption.Foreground(lipgloss.Color("#86BBD8"))

	// Blurred inherits from focused, with a hidden border
	t.Blurred = t.Focused
	t.Blurred.Base = t.Blurred.Base.BorderStyle(lipgloss.HiddenBorder())

	return t
}
