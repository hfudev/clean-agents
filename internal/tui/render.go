package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/fuhanxi/clean-agents/internal/cleaner"
	"github.com/fuhanxi/clean-agents/internal/rule"
	"github.com/fuhanxi/clean-agents/internal/scanner"
)

var (
	okBadgeStyle      = lipgloss.NewStyle().Bold(true).Foreground(colorGreen)
	errBadgeStyle     = lipgloss.NewStyle().Bold(true).Foreground(colorRed)
	planBadgeStyle    = lipgloss.NewStyle().Bold(true).Foreground(colorCyan)
	skipBadgeStyle    = lipgloss.NewStyle().Foreground(colorMuted)
	versionBadgeStyle = lipgloss.NewStyle().Foreground(colorCyan).Bold(true)
	doneBadgeStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(colorGreen).Padding(0, 1)
	dryBadgeStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(colorAmber).Padding(0, 1)
	infoBadgeStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(colorCyan).Padding(0, 1)
	sectionStyle      = lipgloss.NewStyle().Bold(true).Foreground(colorAccent)
)

func renderFrame(badge, content string) string {
	header := appBadgeStyle.Render("clean-agents")
	if badge != "" {
		header += " " + badge
	}
	card := cardStyle.Render(strings.TrimRight(content, "\n"))
	var b strings.Builder
	b.WriteString("\n  " + header + "\n")
	b.WriteString(lipgloss.NewStyle().MarginLeft(2).Render(card) + "\n")
	return b.String()
}

// RenderVersion formats the version output in the shared visual style.
func RenderVersion(version string) string {
	return "\n  " + appBadgeStyle.Render("clean-agents") + " " + versionBadgeStyle.Render(version) + "\n\n"
}

// RenderInfo formats a status notice (e.g. "Nothing to clean.", "Aborted.") in the shared visual style.
func RenderInfo(msg string) string {
	return "\n  " + appBadgeStyle.Render("clean-agents") + " " + dimStyle.Render("·") + " " + dimStyle.Render(msg) + "\n\n"
}

// RenderUsage formats the CLI help screen using the same Lip Gloss system as the TUI.
func RenderUsage(version string) string {
	var b strings.Builder
	b.WriteString(boldStyle.Render("Uninstall AI coding agents package-manager-first and clean residual files.") + "\n\n")

	b.WriteString(sectionStyle.Render("Commands") + "\n")
	cmds := [][2]string{
		{"clean [agent...]", "Interactive TUI (or CLI) to clean residual files"},
		{"uninstall [agent...]", "Uninstall via package manager first, then clean residuals"},
		{"scan [agent...]", "Inspect installed packages and residual disk usage"},
		{"doctor [agent...]", "Full check including shell rc, processes, and git worktrees"},
		{"list", "List supported built-in and custom agent rules"},
		{"version", "Show version information"},
	}
	for _, c := range cmds {
		fmt.Fprintf(&b, "  %s  %s\n", keyStyle.Render(fmt.Sprintf("%-22s", c[0])), descStyle.Render(c[1]))
	}

	b.WriteString("\n" + sectionStyle.Render("Common Flags") + "\n")
	flags := [][2]string{
		{"--include-data", "Pre-select/include data tier (session history/state)"},
		{"--purge", "Pre-select/include config tier (settings/credentials)"},
		{"--dry-run", "Preview actions without modifying anything"},
		{"--yes", "Skip interactive TUI and confirmation prompt"},
		{"--permanent", "Delete permanently instead of moving to Trash"},
		{"--json", "Output machine-readable JSON"},
	}
	for _, f := range flags {
		fmt.Fprintf(&b, "  %s  %s\n", sizeStyle.Render(fmt.Sprintf("%-22s", f[0])), descStyle.Render(f[1]))
	}

	b.WriteString("\n" + calloutInfoStyle.Render(strings.Join([]string{
		"In a terminal without --yes/--dry-run/--json, clean & uninstall open an interactive TUI.",
		"Removed files are moved to Trash by default. Custom rules: ~/.config/clean-agents/rules/*.yaml",
	}, "\n")))

	return renderFrame(versionBadgeStyle.Render(version), b.String())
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
	return renderFrame(infoBadgeStyle.Render("LIST"), b.String())
}

// RenderScan formats `scan` and `doctor` output.
func RenderScan(reports []scanner.AgentReport, repo *scanner.RepoReport, home string, doctor bool) string {
	badge := infoBadgeStyle.Render("SCAN")
	if doctor {
		badge = modeBadgeStyle.Render("DOCTOR")
	}
	if len(reports) == 0 && repo == nil {
		return renderFrame(badge, dimStyle.Render("No installed agents or residual files detected."))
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

		if len(rep.Packages) > 0 {
			for _, p := range rep.Packages {
				tag := ""
				if p.Legacy {
					tag = dimStyle.Render(" [legacy]")
				}
				detail := strings.Join(p.Uninstall, " ")
				if p.Location != "" {
					detail = shortenHome(p.Location, home)
				}
				fmt.Fprintf(&b, "  %s  %s %s%s\n",
					pkgBadge.Render(fmt.Sprintf("[%-9s]", p.Manager)),
					boldStyle.Render(p.Name),
					dimStyle.Render("→ "+detail),
					tag,
				)
			}
		}
		if len(rep.Paths) > 0 {
			for _, p := range rep.Paths {
				tag := ""
				if p.Legacy {
					tag = dimStyle.Render(" [legacy]")
				}
				displayPath := shortenHome(p.Path, home)
				if p.IsDir && !strings.HasSuffix(displayPath, "/") {
					displayPath += "/"
				}
				fmt.Fprintf(&b, "  %s %s  %s%s\n",
					formatTier(p.Tier),
					sizeStyle.Render(fmt.Sprintf("%9s", formatBytes(p.Size))),
					displayPath,
					tag,
				)
			}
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
			fmt.Fprintf(&b, "  %s  %s\n", warnStyle.Render("[worktree ]"), shortenHome(wt, home))
		}
		for _, f := range repo.TempArtifacts {
			fmt.Fprintf(&b, "  %s  %s\n", cacheBadge.Render("[temp     ]"), shortenHome(f, home))
		}
		for _, f := range repo.ProtectedFiles {
			fmt.Fprintf(&b, "  %s  %s\n", dimStyle.Render("[protected]"), shortenHome(f, home))
		}
	}

	b.WriteString("\n" + summaryBarStyle.Render(fmt.Sprintf("Total residual disk usage: %s", formatBytes(grandTotal))))
	return renderFrame(badge, b.String())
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
				statusBadge = okBadgeStyle.Render("✓ ok     ")
				okCount++
			case "planned":
				statusBadge = planBadgeStyle.Render("○ planned")
				planCount++
			case "skipped":
				statusBadge = skipBadgeStyle.Render("– skipped")
				skipCount++
			default:
				statusBadge = errBadgeStyle.Render("✗ error  ")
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
		return renderFrame(dryBadgeStyle.Render("DRY-RUN"), b.String())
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
		return renderFrame(calloutWarnStyle.UnsetBorderLeft().UnsetPaddingLeft().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(colorAmber).Padding(0, 1).Render("DONE WITH ERRORS"), b.String())
	}
	b.WriteString(summaryBarStyle.Render(summary))
	return renderFrame(doneBadgeStyle.Render("DONE"), b.String())
}
