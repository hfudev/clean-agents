package tui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"

	"github.com/fuhanxi/clean-agents/internal/rule"
	"github.com/fuhanxi/clean-agents/internal/scanner"
)

const (
	defaultTermWidth  = 90
	defaultTermHeight = 28
	minCardWidth      = 54
	maxCardWidth      = 102
	cardOuterPadding  = 4 // left margin (2) + right breathing room (2)
	cardChromeWidth   = 6 // rounded border (2) + horizontal padding (4)
	tagLabelWidth     = 9
)

type frameSpec struct {
	badge  string
	header string
	body   string
	notice string
	footer string
	width  int // terminal width; <=0 falls back to detected terminal width
}

func renderFrame(spec frameSpec) string {
	termW := spec.width
	if termW <= 0 {
		termW = terminalWidth()
	}

	header := appBadgeStyle.Render("clean-agents")
	if spec.badge != "" {
		header += " " + spec.badge
	}
	if spec.header != "" {
		header += "    " + spec.header
	}

	card := cardStyle.Width(cardWidthFor(termW)).Render(strings.TrimRight(spec.body, "\n"))

	var out strings.Builder
	out.WriteString("\n  " + header + "\n")
	out.WriteString(lipgloss.NewStyle().MarginLeft(2).Render(card) + "\n")
	if spec.notice != "" {
		out.WriteString("  " + warnStyle.Render("▲ "+spec.notice) + "\n")
	}
	if spec.footer != "" {
		out.WriteString("  " + spec.footer + "\n")
	}
	return out.String()
}

func terminalWidth() int {
	if w, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil && w > 0 {
		return w
	}
	return defaultTermWidth
}

func cardWidthFor(termWidth int) int {
	w := termWidth - cardOuterPadding
	if w > maxCardWidth {
		return maxCardWidth
	}
	if w < minCardWidth {
		return minCardWidth
	}
	return w
}

func innerWidthFor(termWidth int) int {
	return cardWidthFor(termWidth) - cardChromeWidth
}

func renderTag(label string, style lipgloss.Style) string {
	r := []rune(label)
	if len(r) > tagLabelWidth {
		label = string(r[:tagLabelWidth])
	}
	return style.Render(fmt.Sprintf("[%-*s]", tagLabelWidth, label))
}

func formatTierTag(t rule.Tier) string {
	switch t {
	case rule.TierCache:
		return renderTag(string(t), tagCacheStyle)
	case rule.TierData:
		return renderTag(string(t), tagDataStyle)
	case rule.TierConfig:
		return renderTag(string(t), tagConfigStyle)
	default:
		return renderTag(string(t), tagMutedStyle)
	}
}

func formatPkgTag(manager string) string {
	if manager == "" {
		manager = "pkg"
	}
	return renderTag(manager, tagPkgStyle)
}

func renderCheckRow(focused, selected bool, content string) string {
	cursor := "  "
	if focused {
		cursor = cursorStyle.Render("▸ ")
	}
	box := uncheckedStyle.Render("[ ]")
	if selected {
		box = checkedStyle.Render("[✓]")
	}
	return fmt.Sprintf("%s%s %s", cursor, box, content)
}

func renderHelp(pairs [][2]string) string {
	parts := make([]string, 0, len(pairs))
	for _, p := range pairs {
		parts = append(parts, keyStyle.Render(p[0])+" "+descStyle.Render(p[1]))
	}
	return strings.Join(parts, dimStyle.Render("  ·  "))
}

func visibleWindow(cursor, total, maxVisible int) (int, int) {
	if total <= maxVisible {
		return 0, total
	}
	start := cursor - maxVisible/2
	if start < 0 {
		start = 0
	}
	if start+maxVisible > total {
		start = total - maxVisible
	}
	return start, start + maxVisible
}

func formatDisplayPath(p scanner.FoundPath, home string) string {
	displayPath := shortenHome(p.Path, home)
	if p.IsDir && !strings.HasSuffix(displayPath, string(os.PathSeparator)) {
		displayPath += string(os.PathSeparator)
	}
	return displayPath
}

func shortenHome(p, home string) string {
	if home == "" {
		return p
	}
	if p == home {
		return "~"
	}
	prefix := home + string(os.PathSeparator)
	if strings.HasPrefix(p, prefix) {
		return "~" + string(os.PathSeparator) + strings.TrimPrefix(p, prefix)
	}
	return p
}

func truncateMiddle(s string, maxLen int) string {
	r := []rune(s)
	if len(r) <= maxLen || maxLen < 5 {
		return s
	}
	head := (maxLen - 1) / 2
	tail := maxLen - 1 - head
	return string(r[:head]) + "…" + string(r[len(r)-tail:])
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(b)/float64(div), "KMGTPE"[exp])
}
