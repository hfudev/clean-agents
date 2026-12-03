package tui

import (
	"fmt"
	"strings"

	"github.com/fuhanxi/clean-agents/internal/cleaner"
)

func (m Model) View() string {
	var body string
	var footer string

	switch m.step {
	case stepSelectAgents:
		body = m.viewSelectAgents()
		footer = renderHelp([][2]string{
			{"↑/↓", "move"},
			{"space", "toggle"},
			{"a", "all"},
			{"enter", "next"},
			{"q", "quit"},
		})
	case stepSelectItems:
		body = m.viewSelectItems()
		pairs := [][2]string{
			{"↑/↓", "move"},
			{"space", "toggle"},
			{"a", "all"},
		}
		if !m.cfg.SkipAgentStep {
			pairs = append(pairs, [2]string{"backspace", "back"})
		}
		pairs = append(pairs, [2]string{"enter", "confirm"}, [2]string{"q", "quit"})
		footer = renderHelp(pairs)
	case stepConfirm:
		body = m.viewConfirm()
		footer = renderHelp([][2]string{
			{"y / enter", "proceed"},
			{"n / esc", "back"},
			{"q", "quit"},
		})
	}

	return renderFrame(frameSpec{
		badge:  modeBadgeStyle.Render(strings.ToUpper(string(m.cfg.Mode))),
		header: m.renderStepper(),
		body:   body,
		notice: m.notice,
		footer: footer,
		width:  m.width,
	})
}

func (m Model) renderStepper() string {
	type stepLabel struct {
		s     step
		label string
	}
	steps := []stepLabel{
		{stepSelectAgents, "1. Agents"},
		{stepSelectItems, "2. Items"},
		{stepConfirm, "3. Confirm"},
	}
	if m.cfg.SkipAgentStep {
		steps = []stepLabel{
			{stepSelectItems, "1. Items"},
			{stepConfirm, "2. Confirm"},
		}
	}

	crumbs := make([]string, 0, len(steps))
	for _, st := range steps {
		switch {
		case st.s == m.step:
			crumbs = append(crumbs, stepActiveStyle.Render(st.label))
		case st.s < m.step:
			crumbs = append(crumbs, stepDoneStyle.Render("✓ "+st.label))
		default:
			crumbs = append(crumbs, stepMutedStyle.Render(st.label))
		}
	}
	return strings.Join(crumbs, dimStyle.Render("  →  "))
}

func (m Model) viewSelectAgents() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(fmt.Sprintf("Select agents to %s", m.cfg.Mode)) + "\n")
	b.WriteString(dimStyle.Render("Use Space to pick one or more agents, then press Enter.") + "\n\n")

	start, end := visibleWindow(m.agentCursor, len(m.agents), m.listHeight())
	if start > 0 {
		b.WriteString(dimStyle.Render(fmt.Sprintf("  ↑ %d more above", start)) + "\n")
	}

	for i := start; i < end; i++ {
		rep := m.agents[i]
		focused := i == m.agentCursor

		name := fmt.Sprintf("%-18s", rep.Name)
		if focused {
			name = focusTextStyle.Render(name)
		}

		var meta []string
		if m.cfg.Mode == cleaner.ModeUninstall && len(rep.Packages) > 0 {
			meta = append(meta, fmt.Sprintf("%d pkg", len(rep.Packages)))
		}
		meta = append(meta, fmt.Sprintf("%d paths", len(rep.Paths)))

		procWarn := ""
		if len(rep.Processes) > 0 {
			procWarn = "  " + warnStyle.Render(fmt.Sprintf("⚠ %d running", len(rep.Processes)))
		}

		content := fmt.Sprintf("%s %s  %s%s",
			name,
			sizeStyle.Render(fmt.Sprintf("%9s", formatBytes(rep.TotalSize))),
			dimStyle.Render(fmt.Sprintf("(%s · %s)", rep.ID, strings.Join(meta, " · "))),
			procWarn,
		)
		b.WriteString(renderCheckRow(focused, m.agentSelected[i], content) + "\n")
	}

	if end < len(m.agents) {
		b.WriteString(dimStyle.Render(fmt.Sprintf("  ↓ %d more below", len(m.agents)-end)) + "\n")
	}

	b.WriteString("\n")
	b.WriteString(summaryBarStyle.Render(fmt.Sprintf("Selected: %d / %d agent(s)", m.selectedAgentCount(), len(m.agents))))
	return b.String()
}

func (m Model) viewSelectItems() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(fmt.Sprintf("Select items to %s", m.cfg.Mode)) + "\n")
	b.WriteString(dimStyle.Render("Toggle individual files, folders, or packages with Space.") + "\n\n")

	multiAgent := m.selectedAgentCount() > 1
	maxRows := m.listHeight()
	if multiAgent && maxRows > 6 {
		maxRows -= 2
	}
	start, end := visibleWindow(m.itemCursor, len(m.items), maxRows)
	if start > 0 {
		b.WriteString(dimStyle.Render(fmt.Sprintf("  ↑ %d more above", start)) + "\n")
	}

	maxLabelLen := m.innerWidth() - 32
	if maxLabelLen < 20 {
		maxLabelLen = 20
	}

	lastAgent := ""
	for i := start; i < end; i++ {
		it := m.items[i]
		if multiAgent && it.agentID != lastAgent {
			if lastAgent != "" {
				b.WriteString("\n")
			}
			b.WriteString("  " + boldStyle.Render(it.agentName) + " " + dimStyle.Render("("+it.agentID+")") + "\n")
			lastAgent = it.agentID
		}
		focused := i == m.itemCursor
		b.WriteString(renderCheckRow(focused, it.selected, m.formatItem(it, maxLabelLen, focused)) + "\n")
	}

	if end < len(m.items) {
		b.WriteString(dimStyle.Render(fmt.Sprintf("  ↓ %d more below", len(m.items)-end)) + "\n")
	}

	count, bytes := m.selectedSummary()
	b.WriteString("\n")
	b.WriteString(summaryBarStyle.Render(fmt.Sprintf("Selected: %d / %d item(s)  ·  %s", count, len(m.items), formatBytes(bytes))))
	return b.String()
}

func (m Model) viewConfirm() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(fmt.Sprintf("Confirm %s", m.cfg.Mode)) + "\n\n")

	if m.cfg.Permanent {
		b.WriteString(calloutDangerStyle.Width(m.innerWidth()).Render("WARNING: Selected files/folders will be PERMANENTLY DELETED (--permanent).") + "\n\n")
	} else {
		b.WriteString(calloutInfoStyle.Width(m.innerWidth()).Render("Selected files/folders will be moved to Trash.") + "\n\n")
	}

	if running := m.runningSelectedAgents(); len(running) > 0 {
		b.WriteString(calloutWarnStyle.Width(m.innerWidth()).Render("WARNING: Running processes detected ("+strings.Join(running, ", ")+") — quit them first or files may be recreated.") + "\n\n")
	}

	var chosen []selectableItem
	for _, it := range m.items {
		if it.selected {
			chosen = append(chosen, it)
		}
	}

	maxShow := m.listHeight()
	if maxShow > 14 {
		maxShow = 14
	}
	multiAgent := m.selectedAgentCount() > 1
	maxLabelLen := m.innerWidth() - 28
	if maxLabelLen < 20 {
		maxLabelLen = 20
	}

	lastAgent := ""
	for i, it := range chosen {
		if i >= maxShow {
			b.WriteString(dimStyle.Render(fmt.Sprintf("  … and %d more item(s)", len(chosen)-maxShow)) + "\n")
			break
		}
		if multiAgent && it.agentID != lastAgent {
			if lastAgent != "" {
				b.WriteString("\n")
			}
			b.WriteString(boldStyle.Render(it.agentName) + " " + dimStyle.Render("("+it.agentID+")") + "\n")
			lastAgent = it.agentID
		}
		fmt.Fprintf(&b, "  %s\n", m.formatItem(it, maxLabelLen, false))
	}

	count, bytes := m.selectedSummary()
	b.WriteString("\n")
	b.WriteString(summaryBarStyle.Render(fmt.Sprintf("Total: %d item(s)  ·  %s to free", count, formatBytes(bytes))))
	return b.String()
}

func (m Model) formatItem(it selectableItem, maxLabelLen int, focused bool) string {
	if it.kind == itemPackage {
		label := it.pkg.Name
		if it.pkg.Location != "" {
			label = fmt.Sprintf("%s (%s)", it.pkg.Name, shortenHome(it.pkg.Location, m.cfg.Home))
		}
		label = truncateMiddle(label, maxLabelLen)
		if focused {
			label = focusTextStyle.Render(label)
		}
		legacy := ""
		if it.pkg.Legacy {
			legacy = dimStyle.Render(" [legacy]")
		}
		return fmt.Sprintf("%s %9s  %s%s", formatPkgTag(it.pkg.Manager), dimStyle.Render("-"), label, legacy)
	}

	displayPath := truncateMiddle(formatDisplayPath(it.path, m.cfg.Home), maxLabelLen)
	if focused {
		displayPath = focusTextStyle.Render(displayPath)
	}
	legacy := ""
	if it.path.Legacy {
		legacy = dimStyle.Render(" [legacy]")
	}
	return fmt.Sprintf("%s %s  %s%s",
		formatTierTag(it.path.Tier),
		sizeStyle.Render(fmt.Sprintf("%9s", formatBytes(it.path.Size))),
		displayPath,
		legacy,
	)
}
