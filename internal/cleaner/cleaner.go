package cleaner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/fuhanxi/clean-agents/internal/pkgmgr"
	"github.com/fuhanxi/clean-agents/internal/rule"
	"github.com/fuhanxi/clean-agents/internal/scanner"
)

type Mode string

const (
	ModeClean     Mode = "clean"
	ModeUninstall Mode = "uninstall"
)

type Options struct {
	Mode        Mode
	IncludeData bool // clean mode: also remove data tier
	Purge       bool // also remove config tier
	DryRun      bool
	Permanent   bool // bypass Trash and remove directly
	TrashDir    string
}

type ActionRecord struct {
	Kind   string `json:"kind"` // package, binary, app, path
	Target string `json:"target"`
	Detail string `json:"detail,omitempty"`
	Status string `json:"status"` // planned, ok, skipped, error
	Error  string `json:"error,omitempty"`
}

type Result struct {
	AgentID   string         `json:"agent_id"`
	AgentName string         `json:"agent_name"`
	DryRun    bool           `json:"dry_run"`
	Actions   []ActionRecord `json:"actions,omitempty"`
	Freed     int64          `json:"freed_bytes"`
}

func AllowedTiers(opts Options) map[rule.Tier]bool {
	tiers := map[rule.Tier]bool{rule.TierCache: true}
	if opts.Mode == ModeUninstall || opts.IncludeData {
		tiers[rule.TierData] = true
	}
	if opts.Purge {
		tiers[rule.TierConfig] = true
	}
	return tiers
}

// Run executes (or previews when DryRun=true) clean or uninstall for a single agent.
// In uninstall mode, package managers are uninstalled first, then residual paths are re-scanned and cleaned.
func Run(ctx context.Context, runner pkgmgr.Runner, home string, r rule.Rule, opts Options) Result {
	res := Result{
		AgentID:   r.ID,
		AgentName: r.Name,
		DryRun:    opts.DryRun,
	}
	trashDir := opts.TrashDir
	if trashDir == "" {
		trashDir = defaultTrashDir(home)
	}

	sc := scanner.New(runner, home)
	initial := sc.ScanAgent(ctx, r, scanner.Options{})

	if opts.Mode == ModeUninstall {
		// Step 1: Uninstall managed packages first.
		for _, pkg := range initial.Packages {
			if pkg.Manager == "binary" || pkg.Manager == "app" {
				continue
			}
			cmdStr := strings.Join(pkg.Uninstall, " ")
			if opts.DryRun {
				res.Actions = append(res.Actions, ActionRecord{
					Kind:   "package",
					Target: fmt.Sprintf("%s:%s", pkg.Manager, pkg.Name),
					Detail: cmdStr,
					Status: "planned",
				})
				continue
			}
			if _, err := pkgmgr.Uninstall(ctx, runner, pkg); err != nil {
				res.Actions = append(res.Actions, ActionRecord{
					Kind:   "package",
					Target: fmt.Sprintf("%s:%s", pkg.Manager, pkg.Name),
					Detail: cmdStr,
					Status: "error",
					Error:  err.Error(),
				})
				continue
			}
			res.Actions = append(res.Actions, ActionRecord{
				Kind:   "package",
				Target: fmt.Sprintf("%s:%s", pkg.Manager, pkg.Name),
				Detail: cmdStr,
				Status: "ok",
			})
		}

		// Step 2: Remove standalone binaries/apps if still present after package manager uninstall.
		for _, pkg := range initial.Packages {
			if pkg.Manager != "binary" && pkg.Manager != "app" {
				continue
			}
			if !opts.DryRun {
				if _, err := os.Lstat(pkg.Location); os.IsNotExist(err) {
					res.Actions = append(res.Actions, ActionRecord{
						Kind:   pkg.Manager,
						Target: pkg.Location,
						Detail: "already removed by package manager",
						Status: "skipped",
					})
					continue
				}
			}
			rec := removeTarget(pkg.Manager, pkg.Location, home, trashDir, opts)
			res.Actions = append(res.Actions, rec)
		}
	}

	// Step 3: Re-scan residual paths (unless dry-run, where we use the initial scan).
	paths := initial.Paths
	if !opts.DryRun && opts.Mode == ModeUninstall {
		paths = scanner.New(runner, home).ScanAgent(ctx, r, scanner.Options{}).Paths
	}

	tiers := AllowedTiers(opts)
	selected := filterAndPrunePaths(paths, tiers)
	for _, p := range selected {
		rec := removeTarget("path", p.Path, home, trashDir, opts)
		rec.Detail = string(p.Tier)
		if p.Legacy {
			rec.Detail += ",legacy"
		}
		if rec.Status == "ok" || rec.Status == "planned" {
			res.Freed += p.Size
		}
		res.Actions = append(res.Actions, rec)
	}

	return res
}

// Selection represents an explicit set of packages and paths chosen for an agent (e.g. via TUI).
type Selection struct {
	AgentID   string
	AgentName string
	Packages  []pkgmgr.InstalledPkg
	Paths     []scanner.FoundPath
}

// RunSelection executes (or previews when DryRun=true) removal for an explicitly chosen set of packages and paths.
func RunSelection(ctx context.Context, runner pkgmgr.Runner, home string, sel Selection, opts Options) Result {
	res := Result{
		AgentID:   sel.AgentID,
		AgentName: sel.AgentName,
		DryRun:    opts.DryRun,
	}
	trashDir := opts.TrashDir
	if trashDir == "" {
		trashDir = defaultTrashDir(home)
	}

	// Step 1: Uninstall selected managed packages first.
	for _, pkg := range sel.Packages {
		if pkg.Manager == "binary" || pkg.Manager == "app" {
			continue
		}
		cmdStr := strings.Join(pkg.Uninstall, " ")
		if opts.DryRun {
			res.Actions = append(res.Actions, ActionRecord{
				Kind:   "package",
				Target: fmt.Sprintf("%s:%s", pkg.Manager, pkg.Name),
				Detail: cmdStr,
				Status: "planned",
			})
			continue
		}
		if _, err := pkgmgr.Uninstall(ctx, runner, pkg); err != nil {
			res.Actions = append(res.Actions, ActionRecord{
				Kind:   "package",
				Target: fmt.Sprintf("%s:%s", pkg.Manager, pkg.Name),
				Detail: cmdStr,
				Status: "error",
				Error:  err.Error(),
			})
			continue
		}
		res.Actions = append(res.Actions, ActionRecord{
			Kind:   "package",
			Target: fmt.Sprintf("%s:%s", pkg.Manager, pkg.Name),
			Detail: cmdStr,
			Status: "ok",
		})
	}

	// Step 2: Remove selected standalone binaries/apps if still present.
	for _, pkg := range sel.Packages {
		if pkg.Manager != "binary" && pkg.Manager != "app" {
			continue
		}
		if !opts.DryRun {
			if _, err := os.Lstat(pkg.Location); os.IsNotExist(err) {
				res.Actions = append(res.Actions, ActionRecord{
					Kind:   pkg.Manager,
					Target: pkg.Location,
					Detail: "already removed by package manager",
					Status: "skipped",
				})
				continue
			}
		}
		res.Actions = append(res.Actions, removeTarget(pkg.Manager, pkg.Location, home, trashDir, opts))
	}

	// Step 3: Remove selected paths (dropping children covered by a selected parent directory).
	for _, p := range pruneCoveredPaths(sel.Paths) {
		rec := removeTarget("path", p.Path, home, trashDir, opts)
		rec.Detail = string(p.Tier)
		if p.Legacy {
			rec.Detail += ",legacy"
		}
		if rec.Status == "ok" || rec.Status == "planned" {
			res.Freed += p.Size
		}
		res.Actions = append(res.Actions, rec)
	}

	return res
}

// filterAndPrunePaths selects paths in allowed tiers and drops children whose parent dir is also selected.
func filterAndPrunePaths(paths []scanner.FoundPath, allowed map[rule.Tier]bool) []scanner.FoundPath {
	var filtered []scanner.FoundPath
	for _, p := range paths {
		if allowed[p.Tier] {
			filtered = append(filtered, p)
		}
	}
	return pruneCoveredPaths(filtered)
}

func pruneCoveredPaths(paths []scanner.FoundPath) []scanner.FoundPath {
	sorted := append([]scanner.FoundPath(nil), paths...)
	sort.Slice(sorted, func(i, j int) bool {
		return len(sorted[i].Path) < len(sorted[j].Path)
	})

	var out []scanner.FoundPath
	for _, cand := range sorted {
		covered := false
		for _, kept := range out {
			if kept.IsDir && strings.HasPrefix(cand.Path, kept.Path+string(os.PathSeparator)) {
				covered = true
				break
			}
		}
		if !covered {
			out = append(out, cand)
		}
	}
	return out
}

func removeTarget(kind, target, home, trashDir string, opts Options) ActionRecord {
	if err := rule.ValidateSafePath(target, home); err != nil {
		return ActionRecord{Kind: kind, Target: target, Status: "error", Error: err.Error()}
	}
	if opts.DryRun {
		mode := "trash"
		if opts.Permanent {
			mode = "delete"
		}
		return ActionRecord{Kind: kind, Target: target, Detail: mode, Status: "planned"}
	}
	if _, err := os.Lstat(target); os.IsNotExist(err) {
		return ActionRecord{Kind: kind, Target: target, Status: "skipped"}
	}
	if opts.Permanent {
		if err := os.RemoveAll(target); err != nil {
			return ActionRecord{Kind: kind, Target: target, Status: "error", Error: err.Error()}
		}
		return ActionRecord{Kind: kind, Target: target, Status: "ok"}
	}
	dest, err := moveToTrash(target, trashDir)
	if err != nil {
		return ActionRecord{Kind: kind, Target: target, Status: "error", Error: err.Error()}
	}
	return ActionRecord{Kind: kind, Target: target, Detail: "trashed -> " + dest, Status: "ok"}
}

func defaultTrashDir(home string) string {
	if runtime.GOOS == "darwin" {
		return filepath.Join(home, ".Trash")
	}
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return filepath.Join(xdg, "Trash", "files")
	}
	return filepath.Join(home, ".local", "share", "Trash", "files")
}

func moveToTrash(src, trashDir string) (string, error) {
	if err := os.MkdirAll(trashDir, 0o755); err != nil {
		return "", fmt.Errorf("create trash dir: %w", err)
	}
	base := filepath.Base(src)
	dest := filepath.Join(trashDir, base)
	if _, err := os.Lstat(dest); err == nil {
		ts := time.Now().Format("20060102-150405.000")
		dest = filepath.Join(trashDir, fmt.Sprintf("%s-%s", base, ts))
		for i := 1; ; i++ {
			if _, err := os.Lstat(dest); os.IsNotExist(err) {
				break
			}
			dest = filepath.Join(trashDir, fmt.Sprintf("%s-%s-%d", base, ts, i))
		}
	}
	if err := os.Rename(src, dest); err != nil {
		return "", fmt.Errorf("move %s to trash: %w", src, err)
	}
	return dest, nil
}
