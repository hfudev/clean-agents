package tui

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"

	"github.com/fuhanxi/clean-agents/internal/cleaner"
	"github.com/fuhanxi/clean-agents/internal/pkgmgr"
	"github.com/fuhanxi/clean-agents/internal/rule"
	"github.com/fuhanxi/clean-agents/internal/scanner"
)

// Config controls the interactive selection TUI.
type Config struct {
	Mode          cleaner.Mode
	Home          string
	Reports       []scanner.AgentReport
	SkipAgentStep bool
	DefaultTiers  map[rule.Tier]bool
	Permanent     bool
}

// IsTerminal reports whether both stdin and stdout are attached to a TTY.
func IsTerminal() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

// Run launches the interactive multi-select TUI and returns the chosen selections.
// confirmed is false when the user cancels or quits without confirming.
func Run(cfg Config) ([]cleaner.Selection, bool, error) {
	m := NewModel(cfg)
	if len(m.agents) == 0 {
		return nil, false, nil
	}
	if cfg.SkipAgentStep && len(m.items) == 0 {
		return nil, false, nil
	}

	final, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	if err != nil {
		return nil, false, err
	}
	fm := final.(Model)
	if !fm.confirmed {
		return nil, false, nil
	}
	return fm.Selections(), true, nil
}

type step int

const (
	stepSelectAgents step = iota
	stepSelectItems
	stepConfirm
)

type itemKind int

const (
	itemPackage itemKind = iota
	itemPath
)

type selectableItem struct {
	agentID   string
	agentName string
	kind      itemKind
	pkg       pkgmgr.InstalledPkg
	path      scanner.FoundPath
	selected  bool
}

// Model is the Bubble Tea state machine for selecting agents and files/folders.
type Model struct {
	cfg           Config
	step          step
	agents        []scanner.AgentReport
	agentSelected []bool
	agentCursor   int
	items         []selectableItem
	itemCursor    int
	width         int
	height        int
	notice        string
	confirmed     bool
}

var (
	// Palette (adaptive for dark & light terminals)
	colorAccent  = lipgloss.AdaptiveColor{Light: "#5A4FCF", Dark: "#7AA2F7"}
	colorMagenta = lipgloss.AdaptiveColor{Light: "#B030B0", Dark: "#BB9AF7"}
	colorGreen   = lipgloss.AdaptiveColor{Light: "#1E8E3E", Dark: "#9ECE6A"}
	colorAmber   = lipgloss.AdaptiveColor{Light: "#B45309", Dark: "#E0AF68"}
	colorRed     = lipgloss.AdaptiveColor{Light: "#C5221F", Dark: "#F7768E"}
	colorCyan    = lipgloss.AdaptiveColor{Light: "#0E7490", Dark: "#7DCFFF"}
	colorMuted   = lipgloss.AdaptiveColor{Light: "#6B7280", Dark: "#737AA2"}
	colorBorder  = lipgloss.AdaptiveColor{Light: "#D1D5DB", Dark: "#3B4261"}
	colorRowBg   = lipgloss.AdaptiveColor{Light: "#EEF2FF", Dark: "#24283B"}

	appBadgeStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(colorAccent).
			Padding(0, 1)

	modeBadgeStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(colorMagenta).
			Padding(0, 1)

	stepActiveStyle = lipgloss.NewStyle().Bold(true).Foreground(colorAccent)
	stepDoneStyle   = lipgloss.NewStyle().Foreground(colorGreen)
	stepMutedStyle  = lipgloss.NewStyle().Foreground(colorMuted)

	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(colorAccent)
	cursorStyle  = lipgloss.NewStyle().Bold(true).Foreground(colorMagenta)
	checkedStyle = lipgloss.NewStyle().Bold(true).Foreground(colorGreen)
	uncheckedSt  = lipgloss.NewStyle().Foreground(colorMuted)
	dimStyle     = lipgloss.NewStyle().Foreground(colorMuted)
	boldStyle    = lipgloss.NewStyle().Bold(true)
	sizeStyle    = lipgloss.NewStyle().Foreground(colorCyan)
	warnStyle    = lipgloss.NewStyle().Bold(true).Foreground(colorAmber)
	dangerStyle  = lipgloss.NewStyle().Bold(true).Foreground(colorRed)

	cacheBadge  = lipgloss.NewStyle().Bold(true).Foreground(colorGreen)
	dataBadge   = lipgloss.NewStyle().Bold(true).Foreground(colorAmber)
	configBadge = lipgloss.NewStyle().Bold(true).Foreground(colorRed)
	pkgBadge    = lipgloss.NewStyle().Bold(true).Foreground(colorCyan)

	keyStyle  = lipgloss.NewStyle().Bold(true).Foreground(colorAccent)
	descStyle = lipgloss.NewStyle().Foreground(colorMuted)

	cardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder).
			Padding(1, 2)

	calloutWarnStyle = lipgloss.NewStyle().
				Border(lipgloss.ThickBorder(), false, false, false, true).
				BorderForeground(colorAmber).
				Foreground(colorAmber).
				PaddingLeft(1)

	calloutDangerStyle = lipgloss.NewStyle().
				Border(lipgloss.ThickBorder(), false, false, false, true).
				BorderForeground(colorRed).
				Foreground(colorRed).
				Bold(true).
				PaddingLeft(1)

	calloutInfoStyle = lipgloss.NewStyle().
				Border(lipgloss.ThickBorder(), false, false, false, true).
				BorderForeground(colorBorder).
				Foreground(colorMuted).
				PaddingLeft(1)

	summaryBarStyle = lipgloss.NewStyle().
			Foreground(colorCyan).
			Bold(true)
)

// NewModel creates an initialized Model (exported for unit testing).
func NewModel(cfg Config) Model {
	var actionable []scanner.AgentReport
	for _, rep := range cfg.Reports {
		if cfg.Mode == cleaner.ModeUninstall {
			if len(rep.Packages) > 0 || len(rep.Paths) > 0 {
				actionable = append(actionable, rep)
			}
		} else if len(rep.Paths) > 0 {
			actionable = append(actionable, rep)
		}
	}

	m := Model{
		cfg:           cfg,
		step:          stepSelectAgents,
		agents:        actionable,
		agentSelected: make([]bool, len(actionable)),
		width:         90,
		height:        28,
	}
	if cfg.SkipAgentStep {
		for i := range m.agentSelected {
			m.agentSelected[i] = true
		}
		m.buildItems()
		m.step = stepSelectItems
	}
	return m
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		m.notice = ""
		key := msg.String()
		if key == "ctrl+c" || key == "q" {
			m.confirmed = false
			return m, tea.Quit
		}

		switch m.step {
		case stepSelectAgents:
			return m.updateSelectAgents(key)
		case stepSelectItems:
			return m.updateSelectItems(key)
		case stepConfirm:
			return m.updateConfirm(key)
		}
	}
	return m, nil
}

func (m Model) updateSelectAgents(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up", "k":
		if m.agentCursor > 0 {
			m.agentCursor--
		}
	case "down", "j":
		if m.agentCursor < len(m.agents)-1 {
			m.agentCursor++
		}
	case " ":
		if len(m.agentSelected) > 0 {
			m.agentSelected[m.agentCursor] = !m.agentSelected[m.agentCursor]
		}
	case "a":
		allSelected := true
		for _, s := range m.agentSelected {
			if !s {
				allSelected = false
				break
			}
		}
		for i := range m.agentSelected {
			m.agentSelected[i] = !allSelected
		}
	case "esc":
		m.confirmed = false
		return m, tea.Quit
	case "enter":
		anySelected := false
		for _, s := range m.agentSelected {
			if s {
				anySelected = true
				break
			}
		}
		if !anySelected {
			m.notice = "Select at least one agent (press Space)."
			return m, nil
		}
		m.buildItems()
		if len(m.items) == 0 {
			m.notice = "Selected agents have no items to clean."
			return m, nil
		}
		m.step = stepSelectItems
	}
	return m, nil
}

func (m Model) updateSelectItems(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up", "k":
		if m.itemCursor > 0 {
			m.itemCursor--
		}
	case "down", "j":
		if m.itemCursor < len(m.items)-1 {
			m.itemCursor++
		}
	case " ":
		if len(m.items) > 0 {
			m.items[m.itemCursor].selected = !m.items[m.itemCursor].selected
		}
	case "a":
		allSelected := true
		for _, it := range m.items {
			if !it.selected {
				allSelected = false
				break
			}
		}
		for i := range m.items {
			m.items[i].selected = !allSelected
		}
	case "backspace", "esc":
		if !m.cfg.SkipAgentStep {
			m.step = stepSelectAgents
			return m, nil
		}
		m.confirmed = false
		return m, tea.Quit
	case "enter":
		count, _ := m.selectedSummary()
		if count == 0 {
			m.notice = "Select at least one item (press Space)."
			return m, nil
		}
		m.step = stepConfirm
	}
	return m, nil
}

func (m Model) updateConfirm(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "y", "Y", "enter":
		m.confirmed = true
		return m, tea.Quit
	case "n", "N", "esc", "backspace":
		m.step = stepSelectItems
	}
	return m, nil
}

func (m *Model) buildItems() {
	m.items = nil
	m.itemCursor = 0
	for i, rep := range m.agents {
		if !m.agentSelected[i] {
			continue
		}
		if m.cfg.Mode == cleaner.ModeUninstall {
			for _, pkg := range rep.Packages {
				m.items = append(m.items, selectableItem{
					agentID:   rep.ID,
					agentName: rep.Name,
					kind:      itemPackage,
					pkg:       pkg,
					selected:  true,
				})
			}
		}
		for _, p := range rep.Paths {
			m.items = append(m.items, selectableItem{
				agentID:   rep.ID,
				agentName: rep.Name,
				kind:      itemPath,
				path:      p,
				selected:  m.cfg.DefaultTiers[p.Tier],
			})
		}
	}
}

// Selections returns the chosen packages and paths grouped by agent.
func (m Model) Selections() []cleaner.Selection {
	var out []cleaner.Selection
	idx := make(map[string]int)
	for _, it := range m.items {
		if !it.selected {
			continue
		}
		pos, ok := idx[it.agentID]
		if !ok {
			pos = len(out)
			idx[it.agentID] = pos
			out = append(out, cleaner.Selection{
				AgentID:   it.agentID,
				AgentName: it.agentName,
			})
		}
		if it.kind == itemPackage {
			out[pos].Packages = append(out[pos].Packages, it.pkg)
		} else {
			out[pos].Paths = append(out[pos].Paths, it.path)
		}
	}
	return out
}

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

	card := cardStyle.Width(m.cardWidth()).Render(body)

	var out strings.Builder
	out.WriteString("\n")
	out.WriteString("  " + m.renderHeader() + "\n")
	out.WriteString(lipgloss.NewStyle().MarginLeft(2).Render(card) + "\n")
	if m.notice != "" {
		out.WriteString("  " + warnStyle.Render("▲ "+m.notice) + "\n")
	}
	out.WriteString("  " + footer + "\n")
	return out.String()
}

func (m Model) renderHeader() string {
	left := appBadgeStyle.Render("clean-agents") + " " + modeBadgeStyle.Render(strings.ToUpper(string(m.cfg.Mode)))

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

	var crumbs []string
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
	stepper := strings.Join(crumbs, dimStyle.Render("  →  "))
	return left + "    " + stepper
}

func (m Model) viewSelectAgents() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(fmt.Sprintf("Select agents to %s", m.cfg.Mode)) + "\n")
	b.WriteString(dimStyle.Render("Use Space to pick one or more agents, then press Enter.") + "\n\n")

	start, end := visibleWindow(m.agentCursor, len(m.agents), m.listHeight())
	if start > 0 {
		b.WriteString(dimStyle.Render(fmt.Sprintf("  ↑ %d more above", start)) + "\n")
	}
	rowWidth := m.innerWidth()
	for i := start; i < end; i++ {
		rep := m.agents[i]
		isCur := i == m.agentCursor

		cursor := "  "
		if isCur {
			cursor = cursorStyle.Render("▸ ")
		}
		box := uncheckedSt.Render("[ ]")
		if m.agentSelected[i] {
			box = checkedStyle.Render("[✓]")
		}

		name := fmt.Sprintf("%-18s", rep.Name)
		if isCur {
			name = boldStyle.Render(name)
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

		line := fmt.Sprintf("%s%s %s %s  %s%s",
			cursor,
			box,
			name,
			sizeStyle.Render(fmt.Sprintf("%9s", formatBytes(rep.TotalSize))),
			dimStyle.Render(fmt.Sprintf("(%s · %s)", rep.ID, strings.Join(meta, " · "))),
			procWarn,
		)
		if isCur {
			line = lipgloss.NewStyle().Background(colorRowBg).Width(rowWidth).Render(line)
		}
		b.WriteString(line + "\n")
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
	start, end := visibleWindow(m.itemCursor, len(m.items), m.listHeight())
	if start > 0 {
		b.WriteString(dimStyle.Render(fmt.Sprintf("  ↑ %d more above", start)) + "\n")
	}
	rowWidth := m.innerWidth()
	maxPathLen := rowWidth - 30
	if multiAgent {
		maxPathLen -= 13
	}
	if maxPathLen < 20 {
		maxPathLen = 20
	}

	for i := start; i < end; i++ {
		it := m.items[i]
		isCur := i == m.itemCursor

		cursor := "  "
		if isCur {
			cursor = cursorStyle.Render("▸ ")
		}
		box := uncheckedSt.Render("[ ]")
		if it.selected {
			box = checkedStyle.Render("[✓]")
		}
		agentTag := ""
		if multiAgent {
			agentTag = dimStyle.Render(fmt.Sprintf("%-12s ", it.agentID))
		}
		line := fmt.Sprintf("%s%s %s%s", cursor, box, agentTag, m.formatItem(it, maxPathLen))
		if isCur {
			line = lipgloss.NewStyle().Background(colorRowBg).Width(rowWidth).Render(line)
		}
		b.WriteString(line + "\n")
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
		b.WriteString(calloutDangerStyle.Render("WARNING: Selected files/folders will be PERMANENTLY DELETED (--permanent).") + "\n\n")
	} else {
		b.WriteString(calloutInfoStyle.Render("Selected files/folders will be moved to Trash.") + "\n\n")
	}

	if running := m.runningSelectedAgents(); len(running) > 0 {
		b.WriteString(calloutWarnStyle.Render("WARNING: Running processes detected ("+strings.Join(running, ", ")+") — quit them first or files may be recreated.") + "\n\n")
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
	maxPathLen := m.innerWidth() - 26
	if multiAgent {
		maxPathLen -= 13
	}
	if maxPathLen < 20 {
		maxPathLen = 20
	}

	for i, it := range chosen {
		if i >= maxShow {
			b.WriteString(dimStyle.Render(fmt.Sprintf("  … and %d more item(s)", len(chosen)-maxShow)) + "\n")
			break
		}
		agentTag := ""
		if multiAgent {
			agentTag = dimStyle.Render(fmt.Sprintf("%-12s ", it.agentID))
		}
		fmt.Fprintf(&b, "  %s%s\n", agentTag, m.formatItem(it, maxPathLen))
	}

	count, bytes := m.selectedSummary()
	b.WriteString("\n")
	b.WriteString(summaryBarStyle.Render(fmt.Sprintf("Total: %d item(s)  ·  %s to free", count, formatBytes(bytes))))
	return b.String()
}

func (m Model) formatItem(it selectableItem, maxLabelLen int) string {
	if it.kind == itemPackage {
		label := fmt.Sprintf("%s:%s", it.pkg.Manager, it.pkg.Name)
		if it.pkg.Location != "" {
			label = fmt.Sprintf("%s (%s)", it.pkg.Name, shortenHome(it.pkg.Location, m.cfg.Home))
		}
		label = truncateMiddle(label, maxLabelLen)
		legacy := ""
		if it.pkg.Legacy {
			legacy = dimStyle.Render(" [legacy]")
		}
		return fmt.Sprintf("%s %9s  %s%s", pkgBadge.Render("[pkg   ]"), dimStyle.Render("-"), label, legacy)
	}

	tierBadge := formatTier(it.path.Tier)
	displayPath := shortenHome(it.path.Path, m.cfg.Home)
	if it.path.IsDir && !strings.HasSuffix(displayPath, string(os.PathSeparator)) {
		displayPath += string(os.PathSeparator)
	}
	displayPath = truncateMiddle(displayPath, maxLabelLen)
	legacy := ""
	if it.path.Legacy {
		legacy = dimStyle.Render(" [legacy]")
	}
	return fmt.Sprintf("%s %s  %s%s", tierBadge, sizeStyle.Render(fmt.Sprintf("%9s", formatBytes(it.path.Size))), displayPath, legacy)
}

func renderHelp(pairs [][2]string) string {
	parts := make([]string, 0, len(pairs))
	for _, p := range pairs {
		parts = append(parts, keyStyle.Render(p[0])+" "+descStyle.Render(p[1]))
	}
	return strings.Join(parts, dimStyle.Render("  ·  "))
}

func (m Model) cardWidth() int {
	w := m.width - 4
	if w > 102 {
		w = 102
	}
	if w < 54 {
		w = 54
	}
	return w
}

func (m Model) innerWidth() int {
	return m.cardWidth() - 6
}

func (m Model) selectedAgentCount() int {
	n := 0
	for _, s := range m.agentSelected {
		if s {
			n++
		}
	}
	return n
}

func (m Model) runningSelectedAgents() []string {
	selectedIDs := make(map[string]bool)
	for _, it := range m.items {
		if it.selected {
			selectedIDs[it.agentID] = true
		}
	}
	var out []string
	for _, rep := range m.agents {
		if selectedIDs[rep.ID] && len(rep.Processes) > 0 {
			out = append(out, fmt.Sprintf("%s: %d proc(s)", rep.ID, len(rep.Processes)))
		}
	}
	return out
}

func (m Model) selectedSummary() (int, int64) {
	var paths []scanner.FoundPath
	count := 0
	for _, it := range m.items {
		if !it.selected {
			continue
		}
		count++
		if it.kind == itemPath {
			paths = append(paths, it.path)
		}
	}

	var total int64
	for i, p := range paths {
		nested := false
		for j, other := range paths {
			if i != j && other.IsDir && strings.HasPrefix(p.Path, other.Path+string(os.PathSeparator)) {
				nested = true
				break
			}
		}
		if !nested {
			total += p.Size
		}
	}
	return count, total
}

func (m Model) listHeight() int {
	h := m.height - 13
	if h < 5 {
		return 5
	}
	return h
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

func formatTier(t rule.Tier) string {
	label := fmt.Sprintf("[%-6s]", t)
	switch t {
	case rule.TierCache:
		return cacheBadge.Render(label)
	case rule.TierData:
		return dataBadge.Render(label)
	case rule.TierConfig:
		return configBadge.Render(label)
	default:
		return label
	}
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
