package tui

import (
	"fmt"
	"strings"

	"github.com/fuhanxi/clean-agents/internal/cleaner"
	"github.com/fuhanxi/clean-agents/internal/rule"
	"github.com/fuhanxi/clean-agents/internal/scanner"
)

// RenderVersion formats the version output in the shared visual style.
func RenderVersion(version string) string {
	return "\n  " + appBadgeStyle.Render("clean-agents") + " " + versionBadgeStyle.Render(version) + "\n\n"
}

// RenderInfo formats a status notice (e.g. "Nothing to clean.", "Aborted.") in the shared visual style.
func RenderInfo(msg string) string {
	return "\n  " + appBadgeStyle.Render("clean-agents") + " " + dimStyle.Render("·") + " " + dimStyle.Render(msg) + "\n\n"
}

// RenderError formats an error message in the shared visual style.
func RenderError(msg string) string {
	return "\n  " + appBadgeStyle.Render("clean-agents") + " " + dangerBadgeStyle.Render("ERROR") + " " + dangerStyle.Render(msg) + "\n\n"
}

// RenderPrompt formats a non-interactive confirmation prompt in the shared visual style.
func RenderPrompt(msg string) string {
	return "  " + cursorStyle.Render("▸ ") + boldStyle.Render(msg)
}

// RenderUsage formats the CLI help screen using the shared visual system.
func RenderUsage(version string) string {
	innerW := innerWidthFor(terminalWidth())

	var b strings.Builder
	b.WriteString(boldStyle.Render("Package-manager-first uninstaller and residual cleaner for AI coding agents.") + "\n\n")

	b.WriteString(sectionStyle.Render("Commands") + "\n")
	cmds := [][2]string{
		{"clean [agent...]", "Interactive TUI (or CLI) to clean residuals"},
		{"uninstall [agent...]", "Uninstall via package manager, then clean"},
		{"scan [agent...]", "Inspect installed packages and disk usage"},
		{"doctor [agent...]", "Full check: shell rc, processes, worktrees"},
		{"list", "List built-in and custom agent rules"},
		{"version", "Show version information"},
	}
	for _, c := range cmds {
		fmt.Fprintf(&b, "  %s  %s\n", keyStyle.Render(fmt.Sprintf("%-20s", c[0])), descStyle.Render(c[1]))
	}

	b.WriteString("\n" + sectionStyle.Render("Common Flags") + "\n")
	flags := [][2]string{
		{"--include-data", "Include data tier (session history/state)"},
		{"--purge", "Include config tier (settings/credentials)"},
		{"--dry-run", "Preview actions without modifying anything"},
		{"--yes", "Skip interactive TUI and confirmation"},
		{"--permanent", "Delete permanently instead of Trash"},
		{"--json", "Output machine-readable JSON"},
	}
	for _, f := range flags {
		fmt.Fprintf(&b, "  %s  %s\n", sizeStyle.Render(fmt.Sprintf("%-20s", f[0])), descStyle.Render(f[1]))
	}

	b.WriteString("\n" + calloutInfoStyle.Width(innerW).Render(strings.Join([]string{
		"In a terminal without --yes/--dry-run/--json, clean & uninstall open an interactive TUI.",
		"Removed files are moved to Trash by default. Custom rules: ~/.config/clean-agents/rules/*.yaml",
	}, "\n")))

	return renderFrame(frameSpec{
		badge: versionBadgeStyle.Render(version),
		body:  b.String(),
	})
}

// RenderList formats the `list` command output.
func RenderList(rules []rule.Rule) string {
	var b strings.Builder
	b.WriteString(sectionStyle.Render(fmt.Sprintf("Supported Agents (%d)", len(rules))) + "\n\n")
	for _, r := range rules {
		alias := ""
		if len(r.Aliases) > 0 {
			alias = " " + dimStyle.Render("("+strings.Join(r.Aliases, ", ")+")")
		}
		fmt.Fprintf(&b, "  %s  %s%s\n",
			keyStyle.Render(fmt.Sprintf("%-14s", r.ID)),
			boldStyle.Render(r.Name),
			alias,
		)
		if r.Description != "" {
			fmt.Fprintf(&b, "  %-14s  %s\n", "", dimStyle.Render(r.Description))
		}
	}
	return renderFrame(frameSpec{
		badge: infoBadgeStyle.Render("LIST"),
		body:  b.String(),
	})
}

// RenderScan formats `scan` and `doctor` output.
func RenderScan(reports []scanner.AgentReport, repo *scanner.RepoReport, home string, doctor bool) string {
	badge := infoBadgeStyle.Render("SCAN")
	if doctor {
		badge = modeBadgeStyle.Render("DOCTOR")
	}
	if len(reports) == 0 && repo == nil {
		return renderFrame(frameSpec{
			badge: badge,
			body:  dimStyle.Render("No installed agents or residual files detected."),
		})
	}

	var b strings.Builder
	var grandTotal int64
	for i, rep := range reports {
		if i > 0 {
			b.WriteString("\n")
		}
		grandTotal += rep.TotalSize
		header := fmt.Sprintf("%s %s  %s",
			boldStyle.Render(rep.Name),
			dimStyle.Render("("+rep.ID+")"),
			sizeStyle.Render(formatBytes(rep.TotalSize)),
		)
		if len(rep.Processes) > 0 {
			header += "  " + warnStyle.Render(fmt.Sprintf("⚠ %d running", len(rep.Processes)))
		}
		b.WriteString(header + "\n")

		for _, p := range rep.Packages {
			tag := ""
			if p.Legacy {
				tag = dimStyle.Render(" [legacy]")
			}
			detail := strings.Join(p.Uninstall, " ")
			if p.Location != "" {
				detail = shortenHome(p.Location, home)
			}
			fmt.Fprintf(&b, "  %s %9s  %s %s%s\n",
				formatPkgTag(p.Manager),
				dimStyle.Render("-"),
				boldStyle.Render(p.Name),
				dimStyle.Render("→ "+detail),
				tag,
			)
		}
		for _, p := range rep.Paths {
			tag := ""
			if p.Legacy {
				tag = dimStyle.Render(" [legacy]")
			}
			fmt.Fprintf(&b, "  %s %s  %s%s\n",
				formatTierTag(p.Tier),
				sizeStyle.Render(fmt.Sprintf("%9s", formatBytes(p.Size))),
				formatDisplayPath(p, home),
				tag,
			)
		}
		if len(rep.ShellHits) > 0 {
			b.WriteString("  " + dimStyle.Render("Shell RC (read-only):") + "\n")
			for _, h := range rep.ShellHits {
				fmt.Fprintf(&b, "    %s %s\n", dimStyle.Render(fmt.Sprintf("%s:%d:", shortenHome(h.File, home), h.Line)), h.Text)
			}
		}
		if len(rep.Processes) > 0 {
			b.WriteString("  " + warnStyle.Render("Running Processes:") + "\n")
			for _, pr := range rep.Processes {
				fmt.Fprintf(&b, "    %s %s\n", warnStyle.Render(fmt.Sprintf("PID %d", pr.PID)), dimStyle.Render(pr.Command))
			}
		}
		if !rep.HasAnything() {
			b.WriteString("  " + dimStyle.Render("(clean — nothing detected)") + "\n")
		}
	}

	if repo != nil {
		if len(reports) > 0 {
			b.WriteString("\n")
		}
		b.WriteString(sectionStyle.Render("Repository: "+shortenHome(repo.RepoPath, home)) + "\n")
		for _, wt := range repo.StaleWorktrees {
			fmt.Fprintf(&b, "  %s  %s\n", renderTag("worktree", tagWarnStyle), shortenHome(wt, home))
		}
		for _, f := range repo.TempArtifacts {
			fmt.Fprintf(&b, "  %s  %s\n", renderTag("temp", tagCacheStyle), shortenHome(f, home))
		}
		for _, f := range repo.ProtectedFiles {
			fmt.Fprintf(&b, "  %s  %s\n", renderTag("protected", tagMutedStyle), shortenHome(f, home))
		}
	}

	b.WriteString("\n" + summaryBarStyle.Render(fmt.Sprintf("Total residual disk usage: %s", formatBytes(grandTotal))))
	return renderFrame(frameSpec{
		badge: badge,
		body:  b.String(),
	})
}

// RenderResults formats clean/uninstall execution or dry-run results in the shared visual style.
func RenderResults(results []cleaner.Result, home string) string {
	if len(results) == 0 {
		return RenderInfo("Nothing to clean.")
	}

	isDryRun := results[0].DryRun
	hasErr := false
	var totalFreed int64
	okCount, errCount, skipCount, planCount := 0, 0, 0, 0

	var b strings.Builder
	for i, res := range results {
		if i > 0 {
			b.WriteString("\n")
		}
		totalFreed += res.Freed
		fmt.Fprintf(&b, "%s %s  %s\n",
			boldStyle.Render(res.AgentName),
			dimStyle.Render("("+res.AgentID+")"),
			sizeStyle.Render(formatBytes(res.Freed)),
		)
		for _, a := range res.Actions {
			var statusBadge string
			switch a.Status {
			case "ok":
				statusBadge = statusOKStyle.Render("✓ ok     ")
				okCount++
			case "planned":
				statusBadge = statusPlanStyle.Render("○ planned")
				planCount++
			case "skipped":
				statusBadge = statusSkipStyle.Render("– skipped")
				skipCount++
			default:
				statusBadge = statusErrStyle.Render("✗ error  ")
				errCount++
				hasErr = true
			}

			target := shortenHome(a.Target, home)
			detail := ""
			if a.Detail != "" {
				detail = " " + dimStyle.Render("("+a.Detail+")")
			}
			errText := ""
			if a.Error != "" {
				errText = "\n      " + dangerStyle.Render("ERROR: "+a.Error)
			}
			fmt.Fprintf(&b, "  %s  %s %s%s%s\n",
				statusBadge,
				dimStyle.Render(fmt.Sprintf("%-7s", a.Kind)),
				target,
				detail,
				errText,
			)
		}
	}

	b.WriteString("\n")
	if isDryRun {
		b.WriteString(summaryBarStyle.Render(fmt.Sprintf("Planned: %d action(s)  ·  %s to free", planCount, formatBytes(totalFreed))))
		return renderFrame(frameSpec{
			badge: warnBadgeStyle.Render("DRY-RUN"),
			body:  b.String(),
		})
	}

	var parts []string
	if okCount > 0 {
		parts = append(parts, fmt.Sprintf("%d ok", okCount))
	}
	if skipCount > 0 {
		parts = append(parts, fmt.Sprintf("%d skipped", skipCount))
	}
	if errCount > 0 {
		parts = append(parts, fmt.Sprintf("%d error", errCount))
	}
	summary := fmt.Sprintf("Done: %s  ·  %s freed", strings.Join(parts, ", "), formatBytes(totalFreed))
	if hasErr {
		b.WriteString(warnStyle.Render(summary))
		return renderFrame(frameSpec{
			badge: warnBadgeStyle.Render("DONE WITH ERRORS"),
			body:  b.String(),
		})
	}
	b.WriteString(summaryBarStyle.Render(summary))
	return renderFrame(frameSpec{
		badge: doneBadgeStyle.Render("DONE"),
		body:  b.String(),
	})
}
