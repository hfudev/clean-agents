package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/fuhanxi/clean-agents/internal/cleaner"
	"github.com/fuhanxi/clean-agents/internal/pkgmgr"
	"github.com/fuhanxi/clean-agents/internal/rule"
	"github.com/fuhanxi/clean-agents/internal/scanner"
	"github.com/fuhanxi/clean-agents/internal/tui"
)

var version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: cannot resolve home directory: %v\n", err)
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "list":
		os.Exit(runList(home, args))
	case "scan":
		os.Exit(runScan(home, args, false))
	case "doctor":
		os.Exit(runScan(home, args, true))
	case "clean":
		os.Exit(runClean(home, args, cleaner.ModeClean))
	case "uninstall":
		os.Exit(runClean(home, args, cleaner.ModeUninstall))
	case "version", "-v", "--version":
		fmt.Printf("clean-agents %s\n", version)
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", cmd)
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Print(`clean-agents — uninstall AI coding agents via package managers first and clean residual files

Usage:
  clean-agents list [--json]
  clean-agents scan [agent...] [--all] [--check-shell] [--check-processes] [--repo <dir>] [--json]
  clean-agents doctor [agent...] [--repo <dir>] [--json]
  clean-agents clean [agent...] [--include-data] [--purge] [--dry-run] [--yes] [--permanent] [--json]
  clean-agents uninstall [agent...] [--purge] [--dry-run] [--yes] [--permanent] [--json]
  clean-agents version

Notes:
  - In a terminal without --yes/--dry-run/--json, clean and uninstall open an interactive TUI.
  - By default, clean/uninstall moves files to Trash (use --permanent to delete directly).
  - Use --dry-run to preview actions without modifying anything.
  - Custom YAML rules are loaded from ~/.config/clean-agents/rules/*.yaml.
`)
}

func loadRules(home string) ([]rule.Rule, error) {
	return rule.LoadAll(rule.DefaultCustomDir(home))
}

func resolveTargets(all []rule.Rule, names []string) ([]rule.Rule, error) {
	if len(names) == 0 {
		return all, nil
	}
	var out []rule.Rule
	seen := make(map[string]bool)
	for _, n := range names {
		r, ok := rule.Find(all, n)
		if !ok {
			return nil, fmt.Errorf("unknown agent %q (run 'clean-agents list' to see supported agents)", n)
		}
		if !seen[r.ID] {
			seen[r.ID] = true
			out = append(out, r)
		}
	}
	return out, nil
}

func parseInterleaved(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		rest := fs.Args()
		if len(rest) == 0 {
			break
		}
		if rest[0] == "--" {
			pos = append(pos, rest[1:]...)
			break
		}
		pos = append(pos, rest[0])
		args = rest[1:]
	}
	return pos, nil
}

func runList(home string, args []string) int {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "output JSON")
	if _, err := parseInterleaved(fs, args); err != nil {
		return 2
	}

	rules, err := loadRules(home)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	if *asJSON {
		printJSON(rules)
		return 0
	}

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tNAME\tALIASES\tDESCRIPTION")
	for _, r := range rules {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", r.ID, r.Name, strings.Join(r.Aliases, ", "), r.Description)
	}
	_ = tw.Flush()
	return 0
}

func runScan(home string, args []string, doctor bool) int {
	name := "scan"
	if doctor {
		name = "doctor"
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "output JSON")
	showAll := fs.Bool("all", false, "include agents with nothing found")
	checkShell := fs.Bool("check-shell", doctor, "scan shell rc files for residual lines")
	checkProc := fs.Bool("check-processes", doctor, "check running agent processes")
	repoPath := fs.String("repo", "", "scan a git repository for stale worktrees and agent artifacts")
	posArgs, err := parseInterleaved(fs, args)
	if err != nil {
		return 2
	}

	rules, err := loadRules(home)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	targets, err := resolveTargets(rules, posArgs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 2
	}

	ctx := context.Background()
	runner := pkgmgr.OSRunner{}
	sc := scanner.New(runner, home)
	opts := scanner.Options{CheckShell: *checkShell, CheckProcesses: *checkProc}

	var reports []scanner.AgentReport
	for _, r := range targets {
		rep := sc.ScanAgent(ctx, r, opts)
		if rep.HasAnything() || *showAll || len(posArgs) > 0 {
			reports = append(reports, rep)
		}
	}

	var repoRep *scanner.RepoReport
	if *repoPath != "" {
		rr := scanner.ScanRepo(ctx, runner, *repoPath)
		repoRep = &rr
	}

	if *asJSON {
		printJSON(struct {
			Agents []scanner.AgentReport `json:"agents"`
			Repo   *scanner.RepoReport   `json:"repo,omitempty"`
		}{Agents: reports, Repo: repoRep})
		return 0
	}

	if len(reports) == 0 && repoRep == nil {
		fmt.Println("No installed agents or residual files detected.")
		return 0
	}

	var grandTotal int64
	for _, rep := range reports {
		grandTotal += rep.TotalSize
		fmt.Printf("== %s (%s) — %s ==\n", rep.Name, rep.ID, formatBytes(rep.TotalSize))
		if len(rep.Packages) > 0 {
			fmt.Println("  Packages:")
			for _, p := range rep.Packages {
				tag := ""
				if p.Legacy {
					tag = " [legacy]"
				}
				if p.Location != "" {
					fmt.Printf("    [%s] %s (%s)%s\n", p.Manager, p.Name, p.Location, tag)
				} else {
					fmt.Printf("    [%s] %s -> %s%s\n", p.Manager, p.Name, strings.Join(p.Uninstall, " "), tag)
				}
			}
		}
		if len(rep.Paths) > 0 {
			fmt.Println("  Files:")
			for _, p := range rep.Paths {
				tag := ""
				if p.Legacy {
					tag = " [legacy]"
				}
				fmt.Printf("    [%-6s] %8s  %s%s\n", p.Tier, formatBytes(p.Size), p.Path, tag)
			}
		}
		if len(rep.ShellHits) > 0 {
			fmt.Println("  Shell RC References (read-only):")
			for _, h := range rep.ShellHits {
				fmt.Printf("    %s:%d: %s\n", h.File, h.Line, h.Text)
			}
		}
		if len(rep.Processes) > 0 {
			fmt.Println("  Running Processes:")
			for _, pr := range rep.Processes {
				fmt.Printf("    PID %d: %s\n", pr.PID, pr.Command)
			}
		}
		if !rep.HasAnything() {
			fmt.Println("  (clean — nothing detected)")
		}
		fmt.Println()
	}

	if repoRep != nil {
		fmt.Printf("== Repository: %s ==\n", repoRep.RepoPath)
		if len(repoRep.StaleWorktrees) > 0 {
			fmt.Println("  Stale/Agent Worktrees:")
			for _, wt := range repoRep.StaleWorktrees {
				fmt.Printf("    %s\n", wt)
			}
		}
		if len(repoRep.TempArtifacts) > 0 {
			fmt.Println("  Temp Artifacts:")
			for _, f := range repoRep.TempArtifacts {
				fmt.Printf("    %s\n", f)
			}
		}
		if len(repoRep.ProtectedFiles) > 0 {
			fmt.Println("  Protected User Assets (never auto-removed):")
			for _, f := range repoRep.ProtectedFiles {
				fmt.Printf("    %s\n", f)
			}
		}
		fmt.Println()
	}

	fmt.Printf("Total residual disk usage: %s\n", formatBytes(grandTotal))
	return 0
}

func runClean(home string, args []string, mode cleaner.Mode) int {
	fs := flag.NewFlagSet(string(mode), flag.ContinueOnError)
	includeData := fs.Bool("include-data", false, "also remove data tier (session history/state)")
	purge := fs.Bool("purge", false, "also remove config tier (settings/credentials/skills)")
	dryRun := fs.Bool("dry-run", false, "preview actions without modifying anything")
	yes := fs.Bool("yes", false, "skip confirmation prompt")
	permanent := fs.Bool("permanent", false, "permanently delete instead of moving to Trash")
	asJSON := fs.Bool("json", false, "output JSON")
	posArgs, err := parseInterleaved(fs, args)
	if err != nil {
		return 2
	}

	interactive := !*yes && !*asJSON && !*dryRun && tui.IsTerminal()

	if mode == cleaner.ModeUninstall && len(posArgs) == 0 && !interactive {
		fmt.Fprintln(os.Stderr, "error: uninstall requires at least one agent name (e.g. 'clean-agents uninstall gemini-cli')")
		return 2
	}

	rules, err := loadRules(home)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	targets, err := resolveTargets(rules, posArgs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 2
	}

	ctx := context.Background()
	runner := pkgmgr.OSRunner{}
	opts := cleaner.Options{
		Mode:        mode,
		IncludeData: *includeData,
		Purge:       *purge,
		DryRun:      true,
		Permanent:   *permanent,
	}

	if interactive {
		sc := scanner.New(runner, home)
		var reports []scanner.AgentReport
		hasActionable := false
		for _, r := range targets {
			rep := sc.ScanAgent(ctx, r, scanner.Options{CheckProcesses: true})
			reports = append(reports, rep)
			if len(rep.Paths) > 0 || (mode == cleaner.ModeUninstall && len(rep.Packages) > 0) {
				hasActionable = true
			}
		}
		if !hasActionable {
			fmt.Println("Nothing to clean.")
			return 0
		}

		selections, confirmed, err := tui.Run(tui.Config{
			Mode:          mode,
			Home:          home,
			Reports:       reports,
			SkipAgentStep: len(posArgs) > 0,
			DefaultTiers:  cleaner.AllowedTiers(opts),
			Permanent:     *permanent,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 1
		}
		if !confirmed || len(selections) == 0 {
			fmt.Println("Aborted.")
			return 0
		}

		opts.DryRun = false
		var executed []cleaner.Result
		hasErr := false
		for _, sel := range selections {
			res := cleaner.RunSelection(ctx, runner, home, sel, opts)
			if len(res.Actions) > 0 {
				executed = append(executed, res)
				for _, a := range res.Actions {
					if a.Status == "error" {
						hasErr = true
					}
				}
			}
		}
		printResults(executed)
		if hasErr {
			return 1
		}
		return 0
	}

	var plan []cleaner.Result
	totalActions := 0
	for _, r := range targets {
		res := cleaner.Run(ctx, runner, home, r, opts)
		if len(res.Actions) > 0 {
			plan = append(plan, res)
			totalActions += len(res.Actions)
		}
	}

	if totalActions == 0 {
		if *asJSON {
			printJSON(plan)
		} else {
			fmt.Println("Nothing to clean.")
		}
		return 0
	}

	if *dryRun {
		if *asJSON {
			printJSON(plan)
		} else {
			printResults(plan)
		}
		return 0
	}

	if !*yes {
		printResults(plan)
		fmt.Printf("Proceed with %d action(s)? [y/N]: ", totalActions)
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		ans := strings.ToLower(strings.TrimSpace(line))
		if ans != "y" && ans != "yes" {
			fmt.Println("Aborted.")
			return 0
		}
	}

	opts.DryRun = false
	var executed []cleaner.Result
	hasErr := false
	for _, r := range targets {
		res := cleaner.Run(ctx, runner, home, r, opts)
		if len(res.Actions) > 0 {
			executed = append(executed, res)
			for _, a := range res.Actions {
				if a.Status == "error" {
					hasErr = true
				}
			}
		}
	}

	if *asJSON {
		printJSON(executed)
	} else {
		printResults(executed)
	}
	if hasErr {
		return 1
	}
	return 0
}

func printResults(results []cleaner.Result) {
	for _, res := range results {
		prefix := "Executed"
		if res.DryRun {
			prefix = "Plan (dry-run)"
		}
		fmt.Printf("== %s: %s (%s) — %s ==\n", prefix, res.AgentName, res.AgentID, formatBytes(res.Freed))
		for _, a := range res.Actions {
			line := fmt.Sprintf("  [%-7s] %-8s %s", a.Status, a.Kind, a.Target)
			if a.Detail != "" {
				line += " (" + a.Detail + ")"
			}
			if a.Error != "" {
				line += " ERROR: " + a.Error
			}
			fmt.Println(line)
		}
		fmt.Println()
	}
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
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
