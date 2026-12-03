package tui

import "github.com/charmbracelet/lipgloss"

// Palette (adaptive for dark and light terminals).
var (
	colorAccent  = lipgloss.AdaptiveColor{Light: "#5A4FCF", Dark: "#7AA2F7"}
	colorMagenta = lipgloss.AdaptiveColor{Light: "#B030B0", Dark: "#BB9AF7"}
	colorGreen   = lipgloss.AdaptiveColor{Light: "#1E8E3E", Dark: "#9ECE6A"}
	colorAmber   = lipgloss.AdaptiveColor{Light: "#B45309", Dark: "#E0AF68"}
	colorRed     = lipgloss.AdaptiveColor{Light: "#C5221F", Dark: "#F7768E"}
	colorCyan    = lipgloss.AdaptiveColor{Light: "#0E7490", Dark: "#7DCFFF"}
	colorMuted   = lipgloss.AdaptiveColor{Light: "#6B7280", Dark: "#737AA2"}
	colorBorder  = lipgloss.AdaptiveColor{Light: "#D1D5DB", Dark: "#3B4261"}
)

func pillStyle(bg lipgloss.AdaptiveColor) lipgloss.Style {
	return lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(bg).
		Padding(0, 1)
}

func calloutStyle(borderColor, fgColor lipgloss.AdaptiveColor, bold bool) lipgloss.Style {
	s := lipgloss.NewStyle().
		Border(lipgloss.ThickBorder(), false, false, false, true).
		BorderForeground(borderColor).
		Foreground(fgColor).
		PaddingLeft(1)
	if bold {
		s = s.Bold(true)
	}
	return s
}

var (
	// Header pills
	appBadgeStyle    = pillStyle(colorAccent)
	modeBadgeStyle   = pillStyle(colorMagenta)
	infoBadgeStyle   = pillStyle(colorCyan)
	doneBadgeStyle   = pillStyle(colorGreen)
	warnBadgeStyle   = pillStyle(colorAmber)
	dangerBadgeStyle = pillStyle(colorRed)

	// Stepper
	stepActiveStyle = lipgloss.NewStyle().Bold(true).Foreground(colorAccent)
	stepDoneStyle   = lipgloss.NewStyle().Foreground(colorGreen)
	stepMutedStyle  = lipgloss.NewStyle().Foreground(colorMuted)

	// Typography
	titleStyle        = lipgloss.NewStyle().Bold(true).Foreground(colorAccent)
	sectionStyle      = lipgloss.NewStyle().Bold(true).Foreground(colorAccent)
	boldStyle         = lipgloss.NewStyle().Bold(true)
	dimStyle          = lipgloss.NewStyle().Foreground(colorMuted)
	sizeStyle         = lipgloss.NewStyle().Foreground(colorCyan)
	warnStyle         = lipgloss.NewStyle().Bold(true).Foreground(colorAmber)
	dangerStyle       = lipgloss.NewStyle().Bold(true).Foreground(colorRed)
	versionBadgeStyle = lipgloss.NewStyle().Bold(true).Foreground(colorCyan)
	summaryBarStyle   = lipgloss.NewStyle().Bold(true).Foreground(colorCyan)

	// Interactive indicators
	cursorStyle    = lipgloss.NewStyle().Bold(true).Foreground(colorMagenta)
	checkedStyle   = lipgloss.NewStyle().Bold(true).Foreground(colorGreen)
	uncheckedStyle = lipgloss.NewStyle().Foreground(colorMuted)
	focusTextStyle = lipgloss.NewStyle().Bold(true).Foreground(colorAccent)

	// Fixed-width tags
	tagCacheStyle  = lipgloss.NewStyle().Bold(true).Foreground(colorGreen)
	tagDataStyle   = lipgloss.NewStyle().Bold(true).Foreground(colorAmber)
	tagConfigStyle = lipgloss.NewStyle().Bold(true).Foreground(colorRed)
	tagPkgStyle    = lipgloss.NewStyle().Bold(true).Foreground(colorCyan)
	tagWarnStyle   = lipgloss.NewStyle().Bold(true).Foreground(colorAmber)
	tagMutedStyle  = lipgloss.NewStyle().Foreground(colorMuted)

	// Execution status badges
	statusOKStyle   = lipgloss.NewStyle().Bold(true).Foreground(colorGreen)
	statusPlanStyle = lipgloss.NewStyle().Bold(true).Foreground(colorCyan)
	statusSkipStyle = lipgloss.NewStyle().Foreground(colorMuted)
	statusErrStyle  = lipgloss.NewStyle().Bold(true).Foreground(colorRed)

	// Help bar
	keyStyle  = lipgloss.NewStyle().Bold(true).Foreground(colorAccent)
	descStyle = lipgloss.NewStyle().Foreground(colorMuted)

	// Containers & callouts
	cardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder).
			Padding(1, 2)

	calloutInfoStyle   = calloutStyle(colorBorder, colorMuted, false)
	calloutWarnStyle   = calloutStyle(colorAmber, colorAmber, false)
	calloutDangerStyle = calloutStyle(colorRed, colorRed, true)
)
