package tui

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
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
		width:         defaultTermWidth,
		height:        defaultTermHeight,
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
		allSelected := m.selectedAgentCount() == len(m.agentSelected)
		for i := range m.agentSelected {
			m.agentSelected[i] = !allSelected
		}
	case "esc":
		m.confirmed = false
		return m, tea.Quit
	case "enter":
		if m.selectedAgentCount() == 0 {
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

func (m Model) innerWidth() int {
	return innerWidthFor(m.width)
}

func (m Model) listHeight() int {
	h := m.height - 14
	if h < 5 {
		return 5
	}
	return h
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
