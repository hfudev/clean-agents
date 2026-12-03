package pkgmgr

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/fuhanxi/clean-agents/internal/rule"
)

// Runner executes external commands (abstracted for testing).
type Runner interface {
	LookPath(file string) (string, error)
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}

type OSRunner struct{}

func (OSRunner) LookPath(file string) (string, error) {
	return exec.LookPath(file)
}

func (OSRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, name, args...).CombinedOutput()
}

type InstalledPkg struct {
	Manager   string   `json:"manager"`
	Name      string   `json:"name"`
	Legacy    bool     `json:"legacy,omitempty"`
	Note      string   `json:"note,omitempty"`
	Location  string   `json:"location,omitempty"`
	Uninstall []string `json:"uninstall,omitempty"`
}

// Detector caches per-manager package listings across a single scan run.
type Detector struct {
	runner Runner
	home   string
	cache  map[string]map[string]bool
}

func NewDetector(runner Runner, home string) *Detector {
	return &Detector{
		runner: runner,
		home:   home,
		cache:  make(map[string]map[string]bool),
	}
}

// Detect checks which PackageSpecs are currently installed on this machine.
func (d *Detector) Detect(ctx context.Context, specs []rule.PackageSpec) []InstalledPkg {
	var found []InstalledPkg
	seen := make(map[string]bool)

	for _, spec := range specs {
		key := spec.Manager + ":" + spec.Name
		if seen[key] {
			continue
		}

		switch spec.Manager {
		case "binary", "app":
			p := rule.ExpandPath(spec.Name, d.home)
			if _, err := os.Lstat(p); err == nil {
				seen[key] = true
				found = append(found, InstalledPkg{
					Manager:  spec.Manager,
					Name:     spec.Name,
					Legacy:   spec.Legacy,
					Note:     spec.Note,
					Location: p,
				})
			}
		default:
			installed := d.listManager(ctx, spec.Manager)
			if installed[spec.Name] {
				seen[key] = true
				found = append(found, InstalledPkg{
					Manager:   spec.Manager,
					Name:      spec.Name,
					Legacy:    spec.Legacy,
					Note:      spec.Note,
					Uninstall: uninstallCommand(spec.Manager, spec.Name),
				})
			}
		}
	}
	return found
}

// Uninstall executes the package manager uninstall command for a package.
// For "binary" and "app" entries, callers should handle file removal/trash directly.
func Uninstall(ctx context.Context, runner Runner, pkg InstalledPkg) (string, error) {
	if len(pkg.Uninstall) == 0 {
		return "", fmt.Errorf("no uninstall command for %s/%s", pkg.Manager, pkg.Name)
	}
	out, err := runner.Run(ctx, pkg.Uninstall[0], pkg.Uninstall[1:]...)
	if err != nil {
		return string(out), fmt.Errorf("%s failed: %w\n%s", strings.Join(pkg.Uninstall, " "), err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

func uninstallCommand(manager, name string) []string {
	switch manager {
	case "brew":
		return []string{"brew", "uninstall", name}
	case "brew-cask":
		return []string{"brew", "uninstall", "--cask", name}
	case "npm":
		return []string{"npm", "uninstall", "-g", name}
	case "pnpm":
		return []string{"pnpm", "remove", "-g", name}
	case "bun":
		return []string{"bun", "remove", "-g", name}
	case "uv":
		return []string{"uv", "tool", "uninstall", name}
	case "pipx":
		return []string{"pipx", "uninstall", name}
	case "cargo":
		return []string{"cargo", "uninstall", name}
	default:
		return nil
	}
}

func (d *Detector) listManager(ctx context.Context, manager string) map[string]bool {
	if cached, ok := d.cache[manager]; ok {
		return cached
	}
	res := make(map[string]bool)
	d.cache[manager] = res

	bin := manager
	if manager == "brew-cask" {
		bin = "brew"
	}
	if _, err := d.runner.LookPath(bin); err != nil {
		return res
	}

	switch manager {
	case "brew":
		out, err := d.runner.Run(ctx, "brew", "list", "--formula", "--full-name", "-1")
		if err != nil {
			return res
		}
		for _, line := range strings.Split(string(out), "\n") {
			name := strings.TrimSpace(line)
			if name != "" {
				res[name] = true
			}
		}
	case "brew-cask":
		out, err := d.runner.Run(ctx, "brew", "list", "--cask", "--full-name", "-1")
		if err != nil {
			return res
		}
		for _, line := range strings.Split(string(out), "\n") {
			name := strings.TrimSpace(line)
			if name != "" {
				res[name] = true
			}
		}
	case "npm":
		out, _ := d.runner.Run(ctx, "npm", "list", "-g", "--depth=0", "--json")
		parseNPMJSON(out, res)
	case "pnpm":
		out, _ := d.runner.Run(ctx, "pnpm", "list", "-g", "--depth=0", "--json")
		parsePNPMJSON(out, res)
	case "bun":
		out, err := d.runner.Run(ctx, "bun", "pm", "ls", "-g")
		if err != nil {
			return res
		}
		parseBunList(out, res)
	case "uv":
		out, err := d.runner.Run(ctx, "uv", "tool", "list")
		if err != nil {
			return res
		}
		for _, line := range strings.Split(string(out), "\n") {
			if line == "" || strings.HasPrefix(line, "-") || strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
				continue
			}
			if fields := strings.Fields(line); len(fields) > 0 {
				res[fields[0]] = true
			}
		}
	case "pipx":
		out, err := d.runner.Run(ctx, "pipx", "list", "--short")
		if err != nil {
			return res
		}
		for _, line := range strings.Split(string(out), "\n") {
			if fields := strings.Fields(line); len(fields) > 0 {
				res[fields[0]] = true
			}
		}
	case "cargo":
		out, err := d.runner.Run(ctx, "cargo", "install", "--list")
		if err != nil {
			return res
		}
		for _, line := range strings.Split(string(out), "\n") {
			if strings.HasPrefix(line, " ") || !strings.HasSuffix(strings.TrimSpace(line), ":") {
				continue
			}
			if fields := strings.Fields(line); len(fields) > 0 {
				res[fields[0]] = true
			}
		}
	}
	return res
}

func parseNPMJSON(out []byte, res map[string]bool) {
	var doc struct {
		Dependencies map[string]any `json:"dependencies"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		return
	}
	for name := range doc.Dependencies {
		res[name] = true
	}
}

func parsePNPMJSON(out []byte, res map[string]bool) {
	var docs []struct {
		Dependencies map[string]any `json:"dependencies"`
	}
	if err := json.Unmarshal(out, &docs); err != nil {
		return
	}
	for _, doc := range docs {
		for name := range doc.Dependencies {
			res[name] = true
		}
	}
}

func parseBunList(out []byte, res map[string]bool) {
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimLeft(line, "├└─│ ")
		if line == "" {
			continue
		}
		token := strings.Fields(line)[0]
		// Strip trailing @version while keeping leading @scope/name.
		if idx := strings.LastIndex(token, "@"); idx > 0 {
			res[token[:idx]] = true
		}
	}
}
