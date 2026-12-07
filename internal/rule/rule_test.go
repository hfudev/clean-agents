package rule_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hfudev/clean-agents/internal/rule"
)

func TestLoadAllAndFind(t *testing.T) {
	rules, err := rule.LoadAll("")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	if len(rules) < 7 {
		t.Fatalf("expected at least 7 embedded rules, got %d", len(rules))
	}

	r, ok := rule.Find(rules, "gemini")
	if !ok || r.ID != "gemini-cli" {
		t.Fatalf("expected alias 'gemini' to resolve to 'gemini-cli', got %v (%v)", r.ID, ok)
	}

	hasLegacy := false
	for _, p := range r.Packages {
		if p.Legacy {
			hasLegacy = true
			break
		}
	}
	if !hasLegacy {
		t.Fatal("expected gemini-cli rule to include legacy/renamed package specs")
	}

	orcaRule, ok := rule.Find(rules, "orca-ide")
	if !ok || orcaRule.ID != "orca" {
		t.Fatalf("expected alias 'orca-ide' to resolve to 'orca', got %v (%v)", orcaRule.ID, ok)
	}

	herdrRule, ok := rule.Find(rules, "herdr-app")
	if !ok || herdrRule.ID != "herdr" {
		t.Fatalf("expected alias 'herdr-app' to resolve to 'herdr', got %v (%v)", herdrRule.ID, ok)
	}

	hermesRule, ok := rule.Find(rules, "hermes-agent")
	if !ok || hermesRule.ID != "hermes" {
		t.Fatalf("expected alias 'hermes-agent' to resolve to 'hermes', got %v (%v)", hermesRule.ID, ok)
	}
}

func TestCustomRuleOverride(t *testing.T) {
	dir := t.TempDir()
	custom := "id: my-agent\nname: My Agent\ndescription: custom test\npaths:\n  - path: \"~/.my-agent\"\n    tier: cache\n"
	if err := os.WriteFile(filepath.Join(dir, "my-agent.yaml"), []byte(custom), 0o644); err != nil {
		t.Fatal(err)
	}

	rules, err := rule.LoadAll(dir)
	if err != nil {
		t.Fatalf("LoadAll with custom dir failed: %v", err)
	}
	if _, ok := rule.Find(rules, "my-agent"); !ok {
		t.Fatal("expected custom rule 'my-agent' to be loaded")
	}
}

func TestValidateSafePath(t *testing.T) {
	home := "/Users/alice"
	unsafe := []string{
		"/",
		home,
		filepath.Join(home, ".config"),
		filepath.Join(home, ".cache"),
		filepath.Join(home, "Library"),
		filepath.Join(home, "Library", "Application Support"),
		"/Applications",
	}
	for _, p := range unsafe {
		if err := rule.ValidateSafePath(p, home); err == nil {
			t.Errorf("expected ValidateSafePath to reject %q", p)
		}
	}

	safe := []string{
		filepath.Join(home, ".gemini", "tmp"),
		filepath.Join(home, ".claude", "debug"),
		filepath.Join(home, ".config", "gemini-cli"),
	}
	for _, p := range safe {
		if err := rule.ValidateSafePath(p, home); err != nil {
			t.Errorf("expected ValidateSafePath to allow %q, got: %v", p, err)
		}
	}
}
