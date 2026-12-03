package rule

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed rules/*.yaml
var embeddedRules embed.FS

// Tier classifies residual files by cleanup risk.
type Tier string

const (
	TierCache  Tier = "cache"
	TierData   Tier = "data"
	TierConfig Tier = "config"
)

type PackageSpec struct {
	Manager string `yaml:"manager" json:"manager"`
	Name    string `yaml:"name" json:"name"`
	Legacy  bool   `yaml:"legacy,omitempty" json:"legacy,omitempty"`
	Note    string `yaml:"note,omitempty" json:"note,omitempty"`
}

type PathSpec struct {
	Path   string   `yaml:"path" json:"path"`
	Tier   Tier     `yaml:"tier" json:"tier"`
	OS     []string `yaml:"os,omitempty" json:"os,omitempty"`
	Legacy bool     `yaml:"legacy,omitempty" json:"legacy,omitempty"`
	Note   string   `yaml:"note,omitempty" json:"note,omitempty"`
}

type Rule struct {
	ID            string        `yaml:"id" json:"id"`
	Name          string        `yaml:"name" json:"name"`
	Aliases       []string      `yaml:"aliases,omitempty" json:"aliases,omitempty"`
	Description   string        `yaml:"description" json:"description"`
	Packages      []PackageSpec `yaml:"packages,omitempty" json:"packages,omitempty"`
	Paths         []PathSpec    `yaml:"paths,omitempty" json:"paths,omitempty"`
	ShellPatterns []string      `yaml:"shell_patterns,omitempty" json:"shell_patterns,omitempty"`
	ProcessNames  []string      `yaml:"process_names,omitempty" json:"process_names,omitempty"`
}

// DefaultCustomDir returns ~/.config/clean-agents/rules.
func DefaultCustomDir(home string) string {
	return filepath.Join(home, ".config", "clean-agents", "rules")
}

// LoadAll loads embedded rules and merges any custom rules from customDir.
// Custom rules with the same ID override embedded rules.
func LoadAll(customDir string) ([]Rule, error) {
	byID := make(map[string]Rule)

	entries, err := fs.ReadDir(embeddedRules, "rules")
	if err != nil {
		return nil, fmt.Errorf("read embedded rules: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		data, err := embeddedRules.ReadFile("rules/" + entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read embedded rule %s: %w", entry.Name(), err)
		}
		var r Rule
		if err := yaml.Unmarshal(data, &r); err != nil {
			return nil, fmt.Errorf("parse embedded rule %s: %w", entry.Name(), err)
		}
		if r.ID == "" {
			return nil, fmt.Errorf("embedded rule %s missing id", entry.Name())
		}
		byID[r.ID] = r
	}

	if customDir != "" {
		customEntries, err := os.ReadDir(customDir)
		if err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("read custom rules dir %s: %w", customDir, err)
		}
		for _, entry := range customEntries {
			if entry.IsDir() {
				continue
			}
			ext := filepath.Ext(entry.Name())
			if ext != ".yaml" && ext != ".yml" {
				continue
			}
			p := filepath.Join(customDir, entry.Name())
			data, err := os.ReadFile(p)
			if err != nil {
				return nil, fmt.Errorf("read custom rule %s: %w", p, err)
			}
			var r Rule
			if err := yaml.Unmarshal(data, &r); err != nil {
				return nil, fmt.Errorf("parse custom rule %s: %w", p, err)
			}
			if r.ID == "" {
				return nil, fmt.Errorf("custom rule %s missing id", p)
			}
			byID[r.ID] = r
		}
	}

	out := make([]Rule, 0, len(byID))
	for _, r := range byID {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// Find matches a rule by ID or alias (case-insensitive).
func Find(rules []Rule, query string) (Rule, bool) {
	q := strings.ToLower(strings.TrimSpace(query))
	for _, r := range rules {
		if strings.ToLower(r.ID) == q {
			return r, true
		}
		for _, a := range r.Aliases {
			if strings.ToLower(a) == q {
				return r, true
			}
		}
	}
	return Rule{}, false
}

// MatchesOS reports whether a PathSpec applies to the current runtime.GOOS.
func (p PathSpec) MatchesOS() bool {
	return len(p.OS) == 0 || slices.Contains(p.OS, runtime.GOOS)
}

// ExpandPath expands a leading ~/ using home.
func ExpandPath(raw, home string) string {
	if raw == "~" {
		return home
	}
	if strings.HasPrefix(raw, "~/") {
		return filepath.Join(home, raw[2:])
	}
	return filepath.Clean(raw)
}

// ValidateSafePath rejects root, home, and shared system directories to prevent catastrophic deletion.
func ValidateSafePath(p, home string) error {
	clean := filepath.Clean(p)
	cleanHome := filepath.Clean(home)
	if clean == "" || clean == "." || clean == "/" || clean == cleanHome {
		return fmt.Errorf("refusing unsafe path: %s", p)
	}

	protected := []string{
		"/Applications",
		"/Users",
		"/usr",
		"/usr/local",
		"/usr/local/bin",
		"/opt",
		"/opt/homebrew",
		filepath.Join(cleanHome, "Library"),
		filepath.Join(cleanHome, "Library", "Application Support"),
		filepath.Join(cleanHome, "Library", "Caches"),
		filepath.Join(cleanHome, "Library", "Logs"),
		filepath.Join(cleanHome, "Library", "Preferences"),
		filepath.Join(cleanHome, "Library", "Saved Application State"),
		filepath.Join(cleanHome, ".config"),
		filepath.Join(cleanHome, ".cache"),
		filepath.Join(cleanHome, ".local"),
		filepath.Join(cleanHome, ".local", "bin"),
		filepath.Join(cleanHome, ".local", "share"),
		filepath.Join(cleanHome, ".local", "state"),
		filepath.Join(cleanHome, ".Trash"),
	}
	if slices.Contains(protected, clean) {
		return fmt.Errorf("refusing protected directory: %s", clean)
	}
	return nil
}

// ResolvePaths expands ~ and any glob pattern, returning existing safe paths.
func ResolvePaths(raw, home string) ([]string, error) {
	expanded := ExpandPath(raw, home)
	var candidates []string
	if strings.ContainsAny(expanded, "*?[") {
		matches, err := filepath.Glob(expanded)
		if err != nil {
			return nil, err
		}
		candidates = matches
	} else if _, err := os.Lstat(expanded); err == nil {
		candidates = []string{expanded}
	}

	safe := make([]string, 0, len(candidates))
	for _, c := range candidates {
		if err := ValidateSafePath(c, home); err != nil {
			return nil, err
		}
		safe = append(safe, c)
	}
	return safe, nil
}
