package scanner

import (
	"bufio"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/fuhanxi/clean-agents/internal/pkgmgr"
	"github.com/fuhanxi/clean-agents/internal/rule"
)

type FoundPath struct {
	Path   string    `json:"path"`
	Tier   rule.Tier `json:"tier"`
	Size   int64     `json:"size"`
	IsDir  bool      `json:"is_dir"`
	Legacy bool      `json:"legacy,omitempty"`
	Note   string    `json:"note,omitempty"`
}

type ShellHit struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

type ProcessHit struct {
	PID     int    `json:"pid"`
	Command string `json:"command"`
}

type AgentReport struct {
	ID          string                `json:"id"`
	Name        string                `json:"name"`
	Description string                `json:"description"`
	Packages    []pkgmgr.InstalledPkg `json:"packages,omitempty"`
	Paths       []FoundPath           `json:"paths,omitempty"`
	TotalSize   int64                 `json:"total_size"`
	ShellHits   []ShellHit            `json:"shell_hits,omitempty"`
	Processes   []ProcessHit          `json:"processes,omitempty"`
}

func (r AgentReport) HasAnything() bool {
	return len(r.Packages) > 0 || len(r.Paths) > 0 || len(r.ShellHits) > 0 || len(r.Processes) > 0
}

type Options struct {
	CheckShell     bool
	CheckProcesses bool
}

type Scanner struct {
	detector *pkgmgr.Detector
	runner   pkgmgr.Runner
	home     string
}

func New(runner pkgmgr.Runner, home string) *Scanner {
	return &Scanner{
		detector: pkgmgr.NewDetector(runner, home),
		runner:   runner,
		home:     home,
	}
}

func (s *Scanner) ScanAgent(ctx context.Context, r rule.Rule, opts Options) AgentReport {
	report := AgentReport{
		ID:          r.ID,
		Name:        r.Name,
		Description: r.Description,
		Packages:    s.detector.Detect(ctx, r.Packages),
		Paths:       s.scanPaths(r.Paths),
	}
	report.TotalSize = deduplicatedSize(report.Paths)
	if opts.CheckShell {
		report.ShellHits = scanShellFiles(s.home, r.ShellPatterns)
	}
	if opts.CheckProcesses {
		report.Processes = scanProcesses(ctx, s.runner, r.ProcessNames)
	}
	return report
}

func (s *Scanner) scanPaths(specs []rule.PathSpec) []FoundPath {
	var found []FoundPath
	seen := make(map[string]bool)

	for _, spec := range specs {
		if !spec.MatchesOS() {
			continue
		}
		paths, err := rule.ResolvePaths(spec.Path, s.home)
		if err != nil {
			continue
		}
		for _, p := range paths {
			if seen[p] {
				continue
			}
			info, err := os.Lstat(p)
			if err != nil {
				continue
			}
			seen[p] = true
			found = append(found, FoundPath{
				Path:   p,
				Tier:   spec.Tier,
				Size:   entrySize(p, info),
				IsDir:  info.IsDir(),
				Legacy: spec.Legacy,
				Note:   spec.Note,
			})
		}
	}
	return found
}

func entrySize(path string, info os.FileInfo) int64 {
	if !info.IsDir() {
		return info.Size()
	}
	var total int64
	_ = filepath.WalkDir(path, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if fi, err := d.Info(); err == nil {
			total += fi.Size()
		}
		return nil
	})
	return total
}

// deduplicatedSize avoids double-counting a child path when its parent directory is also listed.
func deduplicatedSize(paths []FoundPath) int64 {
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
	return total
}

func scanShellFiles(home string, patterns []string) []ShellHit {
	if len(patterns) == 0 {
		return nil
	}
	files := []string{
		filepath.Join(home, ".zshrc"),
		filepath.Join(home, ".zprofile"),
		filepath.Join(home, ".bashrc"),
		filepath.Join(home, ".bash_profile"),
		filepath.Join(home, ".profile"),
		filepath.Join(home, ".config", "fish", "config.fish"),
	}
	var hits []ShellHit
	for _, f := range files {
		fh, err := os.Open(f)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(fh)
		lineNo := 0
		for sc.Scan() {
			lineNo++
			line := sc.Text()
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			for _, pat := range patterns {
				if strings.Contains(line, pat) {
					hits = append(hits, ShellHit{File: f, Line: lineNo, Text: trimmed})
					break
				}
			}
		}
		fh.Close()
	}
	return hits
}

func scanProcesses(ctx context.Context, runner pkgmgr.Runner, names []string) []ProcessHit {
	if len(names) == 0 {
		return nil
	}
	out, err := runner.Run(ctx, "ps", "-axo", "pid=,comm=,args=")
	if err != nil {
		return nil
	}
	selfPID := os.Getpid()
	var hits []ProcessHit
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		pid, err := strconv.Atoi(fields[0])
		if err != nil || pid == selfPID {
			continue
		}
		comm := filepath.Base(fields[1])
		args := strings.Join(fields[1:], " ")
		if strings.Contains(args, "clean-agents") {
			continue
		}
		for _, target := range names {
			if comm == target || strings.HasSuffix(comm, "/"+target) {
				hits = append(hits, ProcessHit{PID: pid, Command: args})
				break
			}
		}
	}
	return hits
}

type RepoReport struct {
	RepoPath       string   `json:"repo_path"`
	StaleWorktrees []string `json:"stale_worktrees,omitempty"`
	ProtectedFiles []string `json:"protected_files,omitempty"`
	TempArtifacts  []string `json:"temp_artifacts,omitempty"`
}

// ScanRepo inspects a git repository for stale/agent worktrees and agent artifacts,
// explicitly separating protected user files (CLAUDE.md, AGENTS.md, etc.) from temp artifacts.
func ScanRepo(ctx context.Context, runner pkgmgr.Runner, repoPath string) RepoReport {
	abs, err := filepath.Abs(repoPath)
	if err != nil {
		abs = repoPath
	}
	rep := RepoReport{RepoPath: abs}

	if out, err := runner.Run(ctx, "git", "-C", abs, "worktree", "list", "--porcelain"); err == nil {
		var curPath string
		var prunable bool
		flush := func() {
			if curPath != "" && curPath != abs && (prunable || strings.Contains(curPath, ".claude") || strings.Contains(curPath, ".cursor") || strings.Contains(curPath, "worktree")) {
				rep.StaleWorktrees = append(rep.StaleWorktrees, curPath)
			}
			curPath = ""
			prunable = false
		}
		for _, line := range strings.Split(string(out), "\n") {
			switch {
			case strings.HasPrefix(line, "worktree "):
				flush()
				curPath = strings.TrimPrefix(line, "worktree ")
			case strings.HasPrefix(line, "prunable"):
				prunable = true
			}
		}
		flush()
	}

	for _, name := range []string{"CLAUDE.md", "AGENTS.md", "GEMINI.md", ".cursorrules", ".cursor/rules", ".claude/settings.json"} {
		p := filepath.Join(abs, name)
		if _, err := os.Lstat(p); err == nil {
			rep.ProtectedFiles = append(rep.ProtectedFiles, p)
		}
	}
	for _, name := range []string{".aider.tags.cache.v3", ".aider.tags.cache.v4", ".aider.chat.history.md", ".aider.input.history", ".claude/settings.local.json"} {
		p := filepath.Join(abs, name)
		if _, err := os.Lstat(p); err == nil {
			rep.TempArtifacts = append(rep.TempArtifacts, p)
		}
	}
	return rep
}
