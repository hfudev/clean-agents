package tui_test

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/fuhanxi/clean-agents/internal/cleaner"
	"github.com/fuhanxi/clean-agents/internal/pkgmgr"
	"github.com/fuhanxi/clean-agents/internal/rule"
	"github.com/fuhanxi/clean-agents/internal/scanner"
	"github.com/fuhanxi/clean-agents/internal/tui"
)

func keyMsg(k string) tea.KeyMsg {
	switch k {
	case " ":
		return tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "backspace":
		return tea.KeyMsg{Type: tea.KeyBackspace}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	default:
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
	}
}

func sendKeys(m tui.Model, keys ...string) tui.Model {
	var tm tea.Model = m
	for _, k := range keys {
		tm, _ = tm.Update(keyMsg(k))
	}
	return tm.(tui.Model)
}

func TestTwoStepAgentAndFileSelection(t *testing.T) {
	reports := []scanner.AgentReport{
		{
			ID:        "gemini-cli",
			Name:      "Gemini CLI",
			TotalSize: 300,
			Paths: []scanner.FoundPath{
				{Path: "/home/u/.gemini/tmp", Tier: rule.TierCache, Size: 100, IsDir: true},
				{Path: "/home/u/.gemini/history", Tier: rule.TierData, Size: 200, IsDir: true},
			},
		},
		{
			ID:        "codex",
			Name:      "Codex",
			TotalSize: 50,
			Paths: []scanner.FoundPath{
				{Path: "/home/u/.codex/log", Tier: rule.TierCache, Size: 50, IsDir: true},
			},
		},
	}

	m := tui.NewModel(tui.Config{
		Mode:         cleaner.ModeClean,
		Home:         "/home/u",
		Reports:      reports,
		DefaultTiers: map[rule.Tier]bool{rule.TierCache: true},
	})

	if !strings.Contains(m.View(), "Select agents to clean") {
		t.Fatalf("expected agent selection view, got:\n%s", m.View())
	}

	// Select first agent (gemini-cli), move to step 2.
	m = sendKeys(m, " ", "enter")
	if !strings.Contains(m.View(), "Select items to clean") {
		t.Fatalf("expected item selection view, got:\n%s", m.View())
	}
	// Cache is pre-selected; move down to history (data tier) and toggle it on, then confirm.
	m = sendKeys(m, "down", " ", "enter")
	if !strings.Contains(m.View(), "Confirm clean") {
		t.Fatalf("expected confirm view, got:\n%s", m.View())
	}
	m = sendKeys(m, "y")

	sels := m.Selections()
	if len(sels) != 1 || sels[0].AgentID != "gemini-cli" {
		t.Fatalf("expected 1 selection for gemini-cli, got %+v", sels)
	}
	if len(sels[0].Paths) != 2 {
		t.Fatalf("expected 2 selected paths, got %+v", sels[0].Paths)
	}
}

func TestSkipAgentStepStartsAtItems(t *testing.T) {
	reports := []scanner.AgentReport{
		{
			ID:   "codex",
			Name: "Codex",
			Paths: []scanner.FoundPath{
				{Path: "/home/u/.codex/log", Tier: rule.TierCache, Size: 50, IsDir: true},
				{Path: "/home/u/.codex/config.toml", Tier: rule.TierConfig, Size: 10, IsDir: false},
			},
		},
	}

	m := tui.NewModel(tui.Config{
		Mode:          cleaner.ModeClean,
		Home:          "/home/u",
		Reports:       reports,
		SkipAgentStep: true,
		DefaultTiers:  map[rule.Tier]bool{rule.TierCache: true},
	})

	if !strings.Contains(m.View(), "Select items to clean") {
		t.Fatalf("expected item selection view when SkipAgentStep=true, got:\n%s", m.View())
	}
	// Deselect default cache item, select config item instead, then confirm.
	m = sendKeys(m, " ", "down", " ", "enter", "enter")
	sels := m.Selections()
	if len(sels) != 1 || len(sels[0].Paths) != 1 || sels[0].Paths[0].Tier != rule.TierConfig {
		t.Fatalf("expected only config file selected, got %+v", sels)
	}
}

func TestRunningProcessWarningShownInTUI(t *testing.T) {
	reports := []scanner.AgentReport{
		{
			ID:   "cursor",
			Name: "Cursor",
			Paths: []scanner.FoundPath{
				{Path: "/home/u/.cursor", Tier: rule.TierConfig, Size: 100, IsDir: true},
			},
			Processes: []scanner.ProcessHit{
				{PID: 1234, Command: "/Applications/Cursor.app/Contents/MacOS/Cursor"},
			},
		},
	}

	m := tui.NewModel(tui.Config{
		Mode:         cleaner.ModeClean,
		Home:         "/home/u",
		Reports:      reports,
		DefaultTiers: map[rule.Tier]bool{rule.TierConfig: true},
	})

	if !strings.Contains(m.View(), "1 running") {
		t.Fatalf("expected running process badge on agent list, got:\n%s", m.View())
	}

	m = sendKeys(m, " ", "enter", "enter")
	if !strings.Contains(m.View(), "Running processes detected") {
		t.Fatalf("expected running process warning on confirm screen, got:\n%s", m.View())
	}
}

func TestMultiAgentItemsGroupedByAgent(t *testing.T) {
	reports := []scanner.AgentReport{
		{
			ID:   "gemini-cli",
			Name: "Gemini CLI",
			Paths: []scanner.FoundPath{
				{Path: "/home/u/.gemini/tmp", Tier: rule.TierCache, Size: 100, IsDir: true},
			},
		},
		{
			ID:   "codex",
			Name: "Codex",
			Paths: []scanner.FoundPath{
				{Path: "/home/u/.codex/log", Tier: rule.TierCache, Size: 50, IsDir: true},
			},
		},
	}

	m := tui.NewModel(tui.Config{
		Mode:         cleaner.ModeClean,
		Home:         "/home/u",
		Reports:      reports,
		DefaultTiers: map[rule.Tier]bool{rule.TierCache: true},
	})

	// Select all agents and move to step 2.
	m = sendKeys(m, "a", "enter")
	view := m.View()
	if !strings.Contains(view, "Gemini CLI") || !strings.Contains(view, "Codex") {
		t.Fatalf("expected agent group headers in multi-agent item view, got:\n%s", view)
	}
	if !strings.Contains(view, "[cache    ]") {
		t.Fatalf("expected fixed-width tier tag in item view, got:\n%s", view)
	}
}

func TestStaticRenderersShareConsistentStyle(t *testing.T) {
	reports := []scanner.AgentReport{
		{
			ID:        "codex",
			Name:      "Codex",
			TotalSize: 2048,
			Packages: []pkgmgr.InstalledPkg{
				{Manager: "npm", Name: "@openai/codex", Uninstall: []string{"npm", "uninstall", "-g", "@openai/codex"}},
			},
			Paths: []scanner.FoundPath{
				{Path: "/home/u/.codex/log", Tier: rule.TierCache, Size: 2048, IsDir: true},
			},
		},
	}

	scanOut := tui.RenderScan(reports, nil, "/home/u", false)
	for _, want := range []string{"clean-agents", "SCAN", "[npm      ]", "[cache    ]", "~/.codex/log/"} {
		if !strings.Contains(scanOut, want) {
			t.Fatalf("expected RenderScan to contain %q, got:\n%s", want, scanOut)
		}
	}

	errOut := tui.RenderError("something failed")
	if !strings.Contains(errOut, "ERROR") || !strings.Contains(errOut, "something failed") {
		t.Fatalf("expected RenderError to contain ERROR and message, got:\n%s", errOut)
	}

	promptOut := tui.RenderPrompt("Proceed? [y/N]: ")
	if !strings.Contains(promptOut, "Proceed? [y/N]: ") {
		t.Fatalf("expected RenderPrompt to contain prompt text, got:\n%s", promptOut)
	}
}
