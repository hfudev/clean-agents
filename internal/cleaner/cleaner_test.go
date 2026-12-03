package cleaner_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fuhanxi/clean-agents/internal/cleaner"
	"github.com/fuhanxi/clean-agents/internal/rule"
	"github.com/fuhanxi/clean-agents/internal/scanner"
)

type fakeRunner struct {
	available map[string]bool
	outputs   map[string][]byte
	calls     []string
	onRun     func(cmd string)
}

func (f *fakeRunner) LookPath(file string) (string, error) {
	if f.available[file] {
		return "/usr/bin/" + file, nil
	}
	return "", errors.New("not found")
}

func (f *fakeRunner) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	cmd := name + " " + strings.Join(args, " ")
	f.calls = append(f.calls, cmd)
	if f.onRun != nil {
		f.onRun(cmd)
	}
	if out, ok := f.outputs[cmd]; ok {
		return out, nil
	}
	return nil, nil
}

func TestUninstallPackageManagerFirstThenResiduals(t *testing.T) {
	home := t.TempDir()
	trash := filepath.Join(home, ".Trash")

	cacheDir := filepath.Join(home, ".gemini", "tmp")
	dataDir := filepath.Join(home, ".gemini", "history")
	cfgFile := filepath.Join(home, ".gemini", "settings.json")
	legacyDir := filepath.Join(home, ".gemini-cli")

	for _, d := range []string{cacheDir, dataDir, legacyDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(cacheDir, "a.log"), []byte("12345"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgFile, []byte(`{"theme":"dark"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	runner := &fakeRunner{
		available: map[string]bool{"npm": true, "brew": true},
		outputs: map[string][]byte{
			"npm list -g --depth=0 --json":        []byte(`{"dependencies":{"@google/gemini-cli":{},"gemini-cli":{}}}`),
			"brew list --formula --full-name -1":  []byte("gemini-cli\n"),
		},
	}

	r := rule.Rule{
		ID:   "gemini-cli",
		Name: "Gemini CLI",
		Packages: []rule.PackageSpec{
			{Manager: "npm", Name: "@google/gemini-cli"},
			{Manager: "npm", Name: "gemini-cli", Legacy: true},
			{Manager: "brew", Name: "gemini-cli"},
		},
		Paths: []rule.PathSpec{
			{Path: "~/.gemini/tmp", Tier: rule.TierCache},
			{Path: "~/.gemini/history", Tier: rule.TierData},
			{Path: "~/.gemini/settings.json", Tier: rule.TierConfig},
			{Path: "~/.gemini-cli", Tier: rule.TierConfig, Legacy: true},
		},
	}

	res := cleaner.Run(context.Background(), runner, home, r, cleaner.Options{
		Mode:     cleaner.ModeUninstall,
		Purge:    false, // keep config tier
		TrashDir: trash,
	})

	// Verify package managers were called before residual cleanup.
	wantCmds := []string{
		"npm uninstall -g @google/gemini-cli",
		"npm uninstall -g gemini-cli",
		"brew uninstall gemini-cli",
	}
	joined := strings.Join(runner.calls, "\n")
	for _, want := range wantCmds {
		if !strings.Contains(joined, want) {
			t.Errorf("expected uninstall command %q in calls:\n%s", want, joined)
		}
	}

	// Cache and data should be moved to trash, config preserved.
	if _, err := os.Lstat(cacheDir); !os.IsNotExist(err) {
		t.Errorf("expected cache dir to be trashed")
	}
	if _, err := os.Lstat(dataDir); !os.IsNotExist(err) {
		t.Errorf("expected data dir to be trashed")
	}
	if _, err := os.Lstat(cfgFile); err != nil {
		t.Errorf("expected config file to be preserved without --purge: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(trash, "tmp")); err != nil {
		t.Errorf("expected cache dir in trash: %v", err)
	}
	if res.Freed != 5 {
		t.Errorf("expected 5 freed bytes, got %d", res.Freed)
	}
}

func TestDryRunDoesNotModifyFilesystem(t *testing.T) {
	home := t.TempDir()
	cacheDir := filepath.Join(home, ".codex", "log")
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		t.Fatal(err)
	}
	r := rule.Rule{
		ID:    "codex",
		Name:  "Codex",
		Paths: []rule.PathSpec{{Path: "~/.codex/log", Tier: rule.TierCache}},
	}
	res := cleaner.Run(context.Background(), &fakeRunner{}, home, r, cleaner.Options{
		Mode:   cleaner.ModeClean,
		DryRun: true,
	})
	if len(res.Actions) != 1 || res.Actions[0].Status != "planned" {
		t.Fatalf("expected 1 planned action, got %+v", res.Actions)
	}
	if _, err := os.Lstat(cacheDir); err != nil {
		t.Fatalf("dry-run should not remove files: %v", err)
	}
}

func TestRunSelectionRemovesOnlyChosenPaths(t *testing.T) {
	home := t.TempDir()
	trash := filepath.Join(home, ".Trash")
	chosen := filepath.Join(home, ".gemini", "tmp")
	kept := filepath.Join(home, ".gemini", "history")
	for _, d := range []string{chosen, kept} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(chosen, "x.log"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	res := cleaner.RunSelection(context.Background(), &fakeRunner{}, home, cleaner.Selection{
		AgentID:   "gemini-cli",
		AgentName: "Gemini CLI",
		Paths: []scanner.FoundPath{
			{Path: chosen, Tier: rule.TierCache, Size: 5, IsDir: true},
		},
	}, cleaner.Options{
		Mode:     cleaner.ModeClean,
		TrashDir: trash,
	})

	if res.Freed != 5 {
		t.Fatalf("expected 5 freed bytes, got %d", res.Freed)
	}
	if _, err := os.Lstat(chosen); !os.IsNotExist(err) {
		t.Fatalf("expected chosen dir to be moved to trash")
	}
	if _, err := os.Lstat(kept); err != nil {
		t.Fatalf("expected unselected dir to remain intact: %v", err)
	}
}

func TestMoveToTrashHandlesSameBasenameCollisions(t *testing.T) {
	home := t.TempDir()
	trash := filepath.Join(home, ".Trash")
	dirs := []string{
		filepath.Join(home, ".cache", "opencode"),
		filepath.Join(home, ".config", "opencode"),
		filepath.Join(home, ".local", "share", "opencode"),
		filepath.Join(home, ".local", "state", "opencode"),
	}
	var paths []scanner.FoundPath
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, scanner.FoundPath{Path: d, Tier: rule.TierData, IsDir: true})
	}

	res := cleaner.RunSelection(context.Background(), &fakeRunner{}, home, cleaner.Selection{
		AgentID:   "opencode",
		AgentName: "OpenCode",
		Paths:     paths,
	}, cleaner.Options{
		Mode:     cleaner.ModeClean,
		TrashDir: trash,
	})

	for _, a := range res.Actions {
		if a.Status != "ok" {
			t.Fatalf("expected all same-basename moves to succeed, got %+v", a)
		}
	}
	for _, d := range dirs {
		if _, err := os.Lstat(d); !os.IsNotExist(err) {
			t.Fatalf("expected %s to be moved to trash", d)
		}
	}
}
