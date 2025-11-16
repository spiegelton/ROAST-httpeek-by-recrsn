package ui

import "github.com/charmbracelet/lipgloss"

var (
	titleStyle         = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF75B7"))
	subtitleStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF75B7"))
	requestStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("#5F8DC3"))
	responseStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#28A745"))
	wsClientStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#5F8DC3"))
	wsServerStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#28A745"))
	errorStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0000"))
	statusSuccessStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#28A745"))
	statusErrorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#DC3545"))
	headerStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("#6C757D"))
	methodGetStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#5F8DC3"))
	methodPostStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#28A745"))
	methodPutStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFC107"))
	methodDeleteStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#DC3545"))
)
