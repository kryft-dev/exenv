package tui

import "github.com/charmbracelet/lipgloss"

var (
	PrimaryColor = lipgloss.Color("#7D56F4")
	GreenColor   = lipgloss.Color("#04B575")
	YellowColor  = lipgloss.Color("#FFB86C")
	BlueColor    = lipgloss.Color("#8BE9FD")
	MutedColor   = lipgloss.Color("#6272A4")
	RedColor     = lipgloss.Color("#FF5555")
	AmberColor   = lipgloss.Color("#F1FA8C")

	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(PrimaryColor).
			MarginBottom(1)

	SuccessStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(GreenColor)

	WarningStyle = lipgloss.NewStyle().
			Foreground(YellowColor)

	InfoStyle = lipgloss.NewStyle().
			Foreground(BlueColor)

	MutedStyle = lipgloss.NewStyle().
			Foreground(MutedColor)

	CardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(PrimaryColor).
			Padding(1, 2).
			MarginTop(1).
			MarginBottom(1)

	BadgeNew = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(GreenColor).
			Padding(0, 1)

	BadgeModified = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#000000")).
			Background(YellowColor).
			Padding(0, 1)

	BadgeUnchanged = lipgloss.NewStyle().
			Foreground(MutedColor).
			Padding(0, 1)

	BadgeOrphan = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(BlueColor).
			Padding(0, 1)

	BadgeShell = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#000000")).
			Background(AmberColor).
			Padding(0, 1)
)
