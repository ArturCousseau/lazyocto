package gui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ArturCousseau/lazyocto/internal/model"
)

// ANSI helpers. gocui parses these escape sequences in view content.
func color(code, s string) string { return "\x1b[" + code + "m" + s + "\x1b[0m" }
func green(s string) string       { return color("32", s) }
func red(s string) string         { return color("31", s) }
func yellow(s string) string      { return color("33", s) }
func blue(s string) string        { return color("34", s) }
func magenta(s string) string     { return color("35", s) }
func cyan(s string) string        { return color("36", s) }
func dim(s string) string         { return color("2", s) }
func bold(s string) string        { return color("1", s) }

func itoa(n int) string { return strconv.Itoa(n) }

func ago(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return itoa(int(d.Minutes())) + "m"
	case d < 24*time.Hour:
		return itoa(int(d.Hours())) + "h"
	case d < 30*24*time.Hour:
		return itoa(int(d.Hours()/24)) + "d"
	default:
		return itoa(int(d.Hours()/24/30)) + "mo"
	}
}

func checkIcon(s model.CheckState) string {
	switch s {
	case model.CheckPassed:
		return green("✓")
	case model.CheckFailed:
		return red("✗")
	case model.CheckPending:
		return yellow("●")
	default:
		return dim("-")
	}
}

func checkWord(s model.CheckState) string {
	switch s {
	case model.CheckPassed:
		return green("passed")
	case model.CheckFailed:
		return red("failed")
	case model.CheckPending:
		return yellow("pending")
	default:
		return dim("skipped")
	}
}

func review(decision string) string {
	switch decision {
	case "APPROVED":
		return green("approved")
	case "CHANGES_REQUESTED":
		return red("changes requested")
	case "REVIEW_REQUIRED":
		return yellow("review required")
	default:
		return dim("no review")
	}
}

func labels(ls []string) string {
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = magenta(l)
	}
	return strings.Join(out, ", ")
}

// Rows.

func (gui *Gui) repoRows() []string {
	return []string{bold(gui.data.Repo.FullName()) + dim(" → "+gui.data.Repo.DefaultBranch)}
}

func (gui *Gui) prRows() []string {
	rows := make([]string, len(gui.data.PRs))
	for i, pr := range gui.data.PRs {
		num := cyan(fmt.Sprintf("#%-4d", pr.Number))
		title := pr.Title
		if pr.Draft {
			title = dim(title)
		}
		rows[i] = fmt.Sprintf("%s %s %s %s", checkIcon(pr.ChecksState()), num, dim(fmt.Sprintf("%3s", ago(pr.UpdatedAt))), title)
	}
	return rows
}

func (gui *Gui) issueRows() []string {
	rows := make([]string, len(gui.data.Issues))
	for i, is := range gui.data.Issues {
		num := cyan(fmt.Sprintf("#%-4d", is.Number))
		rows[i] = fmt.Sprintf("%s %s %s", num, dim(fmt.Sprintf("%3s", ago(is.UpdatedAt))), is.Title)
	}
	return rows
}

func (gui *Gui) selectedPR() (model.PullRequest, bool) {
	p := gui.list(prsView)
	if p.selected < 0 || p.selected >= len(gui.data.PRs) {
		return model.PullRequest{}, false
	}
	return gui.data.PRs[p.selected], true
}

func (gui *Gui) checkRows() []string {
	pr, ok := gui.selectedPR()
	if !ok {
		return nil
	}
	rows := make([]string, len(pr.Checks))
	for i, c := range pr.Checks {
		rows[i] = fmt.Sprintf("%s %s %s", checkIcon(c.State), c.Name, dim(c.Workflow))
	}
	return rows
}

// renderList rewrites a list view and keeps its selection visible.
func (gui *Gui) renderList(p *listPanel) {
	v, err := gui.g.View(p.view)
	if err != nil {
		return
	}
	rows := p.rows()
	p.selected = min(max(p.selected, 0), max(len(rows)-1, 0))
	v.SetContent(strings.Join(rows, "\n"))
	if len(rows) == 0 {
		v.SetContent(dim("(none)"))
	}
	v.FocusPoint(0, p.selected, true)
}

// Detail pane.

func (gui *Gui) detailTitle() string {
	switch gui.lastList.view {
	case prsView:
		return "Pull Request"
	case issuesView:
		return "Issue"
	case checksView:
		return "Check"
	default:
		return "Repository"
	}
}

func (gui *Gui) renderDetail() {
	v, err := gui.g.View(detailView)
	if err != nil {
		return
	}
	v.SetContent(gui.detailText())
	v.SetOrigin(0, 0)
}

func (gui *Gui) detailText() string {
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }

	switch gui.lastList.view {
	case repoView:
		r := gui.data.Repo
		vis := "public"
		if r.Private {
			vis = "private"
		}
		line("%s", bold(r.FullName()))
		line("%s", r.Description)
		line("")
		line("%s  %s", dim("visibility"), vis)
		line("%s     %s", dim("default"), r.DefaultBranch)
		line("%s       %d", dim("stars"), r.Stars)
		line("%s   %d open", dim("pull reqs"), r.OpenPRs)
		line("%s      %d open", dim("issues"), r.OpenIssues)

	case prsView:
		pr, ok := gui.selectedPR()
		if !ok {
			return dim("No pull request selected.")
		}
		state := green("open")
		if pr.Draft {
			state = dim("draft")
		}
		line("%s %s", cyan(fmt.Sprintf("#%d", pr.Number)), bold(pr.Title))
		line("")
		line("%s   %s by %s, updated %s ago", dim("state"), state, blue(pr.Author), ago(pr.UpdatedAt))
		line("%s  %s ← %s", dim("branch"), pr.BaseRef, pr.HeadRef)
		line("%s  %s", dim("review"), review(pr.ReviewDecision))
		line("%s  %s", dim("checks"), checkWord(pr.ChecksState()))
		line("%s  %s %s in %d files", dim("change"), green(fmt.Sprintf("+%d", pr.Additions)), red(fmt.Sprintf("-%d", pr.Deletions)), pr.ChangedFiles)
		if len(pr.Labels) > 0 {
			line("%s  %s", dim("labels"), labels(pr.Labels))
		}
		line("")
		b.WriteString(markdown(pr.Body))

	case issuesView:
		p := gui.list(issuesView)
		if p.selected >= len(gui.data.Issues) {
			return dim("No issue selected.")
		}
		is := gui.data.Issues[p.selected]
		line("%s %s", cyan(fmt.Sprintf("#%d", is.Number)), bold(is.Title))
		line("")
		line("%s     %s by %s, updated %s ago", dim("state"), green("open"), blue(is.Author), ago(is.UpdatedAt))
		line("%s  %d", dim("comments"), is.Comments)
		if len(is.Labels) > 0 {
			line("%s    %s", dim("labels"), labels(is.Labels))
		}
		line("")
		b.WriteString(markdown(is.Body))

	case checksView:
		pr, ok := gui.selectedPR()
		p := gui.list(checksView)
		if !ok || p.selected >= len(pr.Checks) {
			return dim("No checks for this pull request.")
		}
		c := pr.Checks[p.selected]
		line("%s", bold(c.Name))
		line("")
		line("%s  %s", dim("workflow"), c.Workflow)
		line("%s     %s", dim("state"), checkWord(c.State))
		line("%s  %s", dim("duration"), c.Duration)
		line("%s        %s", dim("pr"), cyan(fmt.Sprintf("#%d", pr.Number)))
		line("")
		line("%s", dim("Logs will show here once real data is wired."))
	}
	return b.String()
}

// markdown gives a light touch of color to Markdown text. A real renderer
// can replace it later.
func markdown(s string) string {
	var b strings.Builder
	inCode := false
	for _, l := range strings.Split(s, "\n") {
		trimmed := strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(trimmed, "```"):
			inCode = !inCode
			b.WriteString(dim(l))
		case inCode:
			b.WriteString(yellow("  " + l))
		case strings.HasPrefix(trimmed, "#"):
			b.WriteString(bold(cyan(strings.TrimLeft(trimmed, "# "))))
		case strings.HasPrefix(trimmed, "- [x]"):
			b.WriteString(green("  ✓") + trimmed[5:])
		case strings.HasPrefix(trimmed, "- [ ]"):
			b.WriteString(dim("  ○") + trimmed[5:])
		case strings.HasPrefix(trimmed, "- "):
			b.WriteString("  • " + trimmed[2:])
		default:
			b.WriteString(l)
		}
		b.WriteString("\n")
	}
	return b.String()
}
