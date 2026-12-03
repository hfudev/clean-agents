package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/hfudev/clean-agents/internal/cleaner"
	"github.com/hfudev/clean-agents/internal/pkgmgr"
	"github.com/hfudev/clean-agents/internal/rule"
	"github.com/hfudev/clean-agents/internal/scanner"
	"github.com/hfudev/clean-agents/internal/tui"
)

var version = "0.2.0"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprint(os.Stderr, tui.RenderError(fmt.Sprintf("cannot resolve home directory: %v", err)))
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
		fmt.Print(tui.RenderVersion(version))
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprint(os.Stderr, tui.RenderError(fmt.Sprintf("unknown command: %s", cmd)))
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Print(tui.RenderUsage(version))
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
		fmt.Fprint(os.Stderr, tui.RenderError(err.Error()))
		return 1
	}
	if *asJSON {
		printJSON(rules)
		return 0
	}

	fmt.Print(tui.RenderList(rules))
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
		fmt.Fprint(os.Stderr, tui.RenderError(err.Error()))
		return 1
	}
	targets, err := resolveTargets(rules, posArgs)
	if err != nil {
		fmt.Fprint(os.Stderr, tui.RenderError(err.Error()))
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

	fmt.Print(tui.RenderScan(reports, repoRep, home, doctor))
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
		fmt.Fprint(os.Stderr, tui.RenderError("uninstall requires at least one agent name (e.g. 'clean-agents uninstall gemini-cli')"))
		return 2
	}

	rules, err := loadRules(home)
	if err != nil {
		fmt.Fprint(os.Stderr, tui.RenderError(err.Error()))
		return 1
	}
	targets, err := resolveTargets(rules, posArgs)
	if err != nil {
		fmt.Fprint(os.Stderr, tui.RenderError(err.Error()))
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
		Elevator:    cleaner.NewSudoElevator(tui.IsTerminal() && !*asJSON),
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
			fmt.Print(tui.RenderInfo("Nothing to clean."))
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
			fmt.Fprint(os.Stderr, tui.RenderError(err.Error()))
			return 1
		}
		if !confirmed || len(selections) == 0 {
			fmt.Print(tui.RenderInfo("Aborted."))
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
		fmt.Print(tui.RenderResults(executed, home))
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
			fmt.Print(tui.RenderInfo("Nothing to clean."))
		}
		return 0
	}

	if *dryRun {
		if *asJSON {
			printJSON(plan)
		} else {
			fmt.Print(tui.RenderResults(plan, home))
		}
		return 0
	}

	if !*yes {
		fmt.Print(tui.RenderResults(plan, home))
		fmt.Print(tui.RenderPrompt(fmt.Sprintf("Proceed with %d action(s)? [y/N]: ", totalActions)))
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		ans := strings.ToLower(strings.TrimSpace(line))
		if ans != "y" && ans != "yes" {
			fmt.Print(tui.RenderInfo("Aborted."))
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
		fmt.Print(tui.RenderResults(executed, home))
	}
	if hasErr {
		return 1
	}
	return 0
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}
