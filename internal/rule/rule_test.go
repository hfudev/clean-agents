package rule_test

import (
	"os"
	"path/filepath"
	"strings"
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

	rexRule, ok := rule.Find(rules, "rex-app")
	if !ok || rexRule.ID != "rex" {
		t.Fatalf("expected alias 'rex-app' to resolve to 'rex', got %v (%v)", rexRule.ID, ok)
	}

	grokBuildRule, ok := rule.Find(rules, "cursor")
	if !ok || grokBuildRule.ID != "grok-build" {
		t.Fatalf("expected alias 'cursor' to resolve to 'grok-build', got %v (%v)", grokBuildRule.ID, ok)
	}
}

func TestRexRule(t *testing.T) {
	rules, err := rule.LoadAll("")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	var rexRule rule.Rule
	for _, query := range []string{"rex", "rex-app", "superlogical-rex", "rex-terminal"} {
		r, ok := rule.Find(rules, query)
		if !ok || r.ID != "rex" {
			t.Fatalf("expected %q to resolve to 'rex', got %q (%v)", query, r.ID, ok)
		}
		rexRule = r
	}

	pkgs := make(map[string]bool, len(rexRule.Packages))
	for _, p := range rexRule.Packages {
		pkgs[p.Manager+":"+p.Name] = true
	}
	for _, want := range []string{"brew-cask:rex-app", "brew-cask:rex-app@snapshot", "app:/Applications/Rex.app"} {
		if !pkgs[want] {
			t.Errorf("expected rex packages to include %q", want)
		}
	}
	if pkgs["brew:rex"] {
		t.Errorf("rex rule must not include unrelated Homebrew formula brew:rex")
	}

	home := "/Users/alice"
	for _, ps := range rexRule.Paths {
		switch ps.Tier {
		case rule.TierCache, rule.TierData, rule.TierConfig:
		default:
			t.Errorf("invalid tier %q for path %q", ps.Tier, ps.Path)
		}
		expanded := rule.ExpandPath(strings.ReplaceAll(ps.Path, "*", "sample"), home)
		if err := rule.ValidateSafePath(expanded, home); err != nil {
			t.Errorf("path %q (expanded %q) failed ValidateSafePath: %v", ps.Path, expanded, err)
		}
	}
}

func TestGrokBuildRule(t *testing.T) {
	rules, err := rule.LoadAll("")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	var gbRule rule.Rule
	for _, query := range []string{"grok-build", "grok-build-app", "grok-build-cli", "grok", "cursor", "cursor-ide", "cursor-agent", "cursor-cli"} {
		r, ok := rule.Find(rules, query)
		if !ok || r.ID != "grok-build" {
			t.Fatalf("expected %q to resolve to 'grok-build', got %q (%v)", query, r.ID, ok)
		}
		gbRule = r
	}

	pkgs := make(map[string]rule.PackageSpec, len(gbRule.Packages))
	for _, p := range gbRule.Packages {
		pkgs[p.Manager+":"+p.Name] = p
	}
	wantPkgs := map[string]bool{
		"brew-cask:grok-build-app":          false,
		"brew-cask:grok-build":              false,
		"brew-cask:cursor":                  true,
		"brew-cask:cursor-cli":              false,
		"npm:@xai-official/grok":            false,
		"pnpm:@xai-official/grok":           false,
		"bun:@xai-official/grok":            false,
		"app:/Applications/Grok Build.app":  false,
		"app:~/Applications/Grok Build.app": false,
		"app:/Applications/Cursor.app":      true,
		"app:~/Applications/Cursor.app":     true,
		"binary:~/.grok/bin/agent-host":     false,
		"binary:~/.grok/bin/grok":           false,
		"binary:~/.grok/bin/agent":          false,
		"binary:~/.grok/bin/gork":           false,
		"binary:~/.local/bin/agent-host":    false,
		"binary:~/.local/bin/grok":          false,
		"binary:~/.local/bin/cursor-agent":  false,
		"binary:/usr/local/bin/grok-build":  false,
		"binary:/usr/local/bin/cursor":      false,
	}
	for key, wantLegacy := range wantPkgs {
		spec, ok := pkgs[key]
		if !ok {
			t.Errorf("expected grok-build packages to include %q", key)
			continue
		}
		if spec.Legacy != wantLegacy {
			t.Errorf("package %q legacy = %v, want %v", key, spec.Legacy, wantLegacy)
		}
	}

	for _, forbidden := range []string{
		"brew:grok",
		"brew-cask:grok-bot",
		"npm:cursor-cli",
		"npm:@vibe-kit/grok-cli",
		"binary:~/.local/bin/agent",
		"binary:/usr/local/bin/agent",
		"binary:~/.local/bin/gork",
	} {
		if _, exists := pkgs[forbidden]; exists {
			t.Errorf("grok-build rule must not include colliding package %q", forbidden)
		}
	}

	home := "/Users/alice"
	sawDownloads := false
	sawBundleCache := false
	for _, ps := range gbRule.Paths {
		switch ps.Tier {
		case rule.TierCache, rule.TierData, rule.TierConfig:
		default:
			t.Errorf("invalid tier %q for path %q", ps.Tier, ps.Path)
		}
		expanded := rule.ExpandPath(strings.ReplaceAll(ps.Path, "*", "sample"), home)
		if err := rule.ValidateSafePath(expanded, home); err != nil {
			t.Errorf("path %q (expanded %q) failed ValidateSafePath: %v", ps.Path, expanded, err)
		}
		if ps.Path == "~/.grok/downloads" {
			sawDownloads = true
			if ps.Tier != rule.TierData {
				t.Errorf("expected ~/.grok/downloads to have tier %q, got %q", rule.TierData, ps.Tier)
			}
		}
		if ps.Path == "~/Library/Caches/com.todesktop.230313mzl4w4u92*" {
			sawBundleCache = true
		}
		if ps.Path == "~/Library/Saved Application State/todesktop.com.ToDesktop-Installer.savedState" {
			t.Errorf("grok-build rule must not include shared ToDesktop installer saved state")
		}
	}
	if !sawDownloads {
		t.Errorf("expected grok-build paths to include ~/.grok/downloads")
	}
	if !sawBundleCache {
		t.Errorf("expected grok-build paths to include ~/Library/Caches/com.todesktop.230313mzl4w4u92*")
	}
}

func TestRuleIDAndAliasUniqueness(t *testing.T) {
	rules, err := rule.LoadAll("")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	seen := make(map[string]string)
	for _, r := range rules {
		idKey := strings.ToLower(strings.TrimSpace(r.ID))
		if idKey == "" {
			t.Fatalf("rule %q has empty id", r.Name)
		}
		if prev, exists := seen[idKey]; exists {
			t.Fatalf("duplicate rule key %q shared by %q and %q", idKey, prev, r.ID)
		}
		seen[idKey] = r.ID

		for _, alias := range r.Aliases {
			key := strings.ToLower(strings.TrimSpace(alias))
			if key == "" {
				t.Fatalf("rule %q has empty alias", r.ID)
			}
			if prev, exists := seen[key]; exists {
				t.Fatalf("duplicate alias %q shared by %q and %q", key, prev, r.ID)
			}
			seen[key] = r.ID
		}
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
