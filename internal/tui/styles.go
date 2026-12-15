package tui

import "github.com/charmbracelet/lipgloss"

var (
	colAccent = lipgloss.Color("212")
	colDim    = lipgloss.Color("244")
	colText   = lipgloss.Color("252")
	colGood   = lipgloss.Color("78")
	colWarn   = lipgloss.Color("214")
	colBad    = lipgloss.Color("203")

	styleHeader = lipgloss.NewStyle().Bold(true).Foreground(colText)
	styleDim    = lipgloss.NewStyle().Foreground(colDim)
	styleAccent = lipgloss.NewStyle().Foreground(colAccent)
	styleGood   = lipgloss.NewStyle().Foreground(colGood)
	styleWarn   = lipgloss.NewStyle().Foreground(colWarn)
	styleBad    = lipgloss.NewStyle().Foreground(colBad)
	styleTitle  = lipgloss.NewStyle().Bold(true).Foreground(colAccent)

	styleTabActive   = lipgloss.NewStyle().Bold(true).Foreground(colAccent).Padding(0, 1)
	styleTabInactive = lipgloss.NewStyle().Foreground(colDim).Padding(0, 1)

	styleSelected = lipgloss.NewStyle().Background(lipgloss.Color("236")).Foreground(colText)
	stylePanel    = lipgloss.NewStyle().Border(lipgloss.NormalBorder(), false, true, false, false).
			BorderForeground(lipgloss.Color("238")).PaddingRight(1)
	styleFooter = lipgloss.NewStyle().Foreground(colDim).Padding(0, 1)
)

func styleCard(width, height int, active bool) lipgloss.Style {
	border := lipgloss.RoundedBorder()
	color := lipgloss.Color("238")
	if active {
		color = colAccent
	}
	return lipgloss.NewStyle().
		Border(border).
		BorderForeground(color).
		Width(width).
		Height(height)
}

func styleCardTitle(active bool) lipgloss.Style {
	if active {
		return lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	}
	return lipgloss.NewStyle().Foreground(colText)
}
