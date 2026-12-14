package gui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ArturCousseau/lazyocto/internal/model"
	"github.com/ArturCousseau/lazyocto/internal/tasks"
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

func prState(pr model.PullRequest) string {
	switch {
	case pr.State == model.StateMerged:
		return magenta("merged")
	case pr.State == model.StateClosed:
		return red("closed")
	case pr.Draft:
		return dim("draft")
	default:
		return green("open")
	}
}

func issueState(is model.Issue) string {
	if is.State == model.StateClosed {
		return magenta("closed")
	}
	return green("open")
}

func labels(ls []string) string {
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = magenta(l)
	}
	return strings.Join(out, ", ")
}

// State filters, cycled with f. The data always holds every state.

var (
	prFilters    = []model.State{model.StateOpen, model.StateMerged, model.StateClosed, ""}
	issueFilters = []model.State{model.StateOpen, model.StateClosed, ""}
)

func filterName(s model.State) string {
	if s == "" {
		return "all"
	}
	return strings.ToLower(string(s))
}

func (gui *Gui) filterSuffix(p *listPanel) string {
	switch p.view {
	case prsView:
		return " (" + filterName(prFilters[gui.prFilter]) + ")"
	case issuesView:
		return " (" + filterName(issueFilters[gui.issueFilter]) + ")"
	}
	return ""
}

func (gui *Gui) prs() []model.PullRequest {
	want := prFilters[gui.prFilter]
	var out []model.PullRequest
	for _, pr := range gui.data.PRs {
		if want == "" || pr.State == want {
			out = append(out, pr)
		}
	}
	return out
}

func (gui *Gui) issues() []model.Issue {
	want := issueFilters[gui.issueFilter]
	var out []model.Issue
	for _, is := range gui.data.Issues {
		if want == "" || is.State == want {
			out = append(out, is)
		}
	}
	return out
}

// Rows.

func (gui *Gui) repoRows() []string {
	if gui.data.Repo.Name == "" {
		return nil
	}
	row := bold(gui.data.Repo.FullName()) + dim(" → "+gui.data.Repo.DefaultBranch)
	if b := gui.localBranch(); b != "" {
		row += dim(" · on ") + green(b)
	}
	return []string{row}
}

func (gui *Gui) prRows() []string {
	prs := gui.prs()
	rows := make([]string, len(prs))
	for i, pr := range prs {
		num := cyan(fmt.Sprintf("#%-4d", pr.Number))
		title := pr.Title
		switch {
		case pr.State == model.StateMerged:
			title = magenta(title)
		case pr.State == model.StateClosed:
			title = red(title)
		case pr.Draft:
			title = dim(title)
		}
		rows[i] = fmt.Sprintf("%s %s %s %s", checkIcon(pr.ChecksState()), num, dim(fmt.Sprintf("%3s", ago(pr.UpdatedAt))), title)
	}
	return rows
}

func (gui *Gui) issueRows() []string {
	issues := gui.issues()
	rows := make([]string, len(issues))
	for i, is := range issues {
		icon := green("○")
		if is.State == model.StateClosed {
			icon = magenta("✓")
		}
		num := cyan(fmt.Sprintf("#%-4d", is.Number))
		rows[i] = fmt.Sprintf("%s %s %s %s", icon, num, dim(fmt.Sprintf("%3s", ago(is.UpdatedAt))), is.Title)
	}
	return rows
}

func (gui *Gui) selectedPR() (model.PullRequest, bool) {
	prs := gui.prs()
	p := gui.list(prsView)
	if p.selected < 0 || p.selected >= len(prs) {
		return model.PullRequest{}, false
	}
	return prs[p.selected], true
}

func (gui *Gui) selectedIssue() (model.Issue, bool) {
	issues := gui.issues()
	p := gui.list(issuesView)
	if p.selected < 0 || p.selected >= len(issues) {
		return model.Issue{}, false
	}
	return issues[p.selected], true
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
		v.SetContent(dim(gui.emptyText(p)))
	}
	v.FocusPoint(0, p.selected, true)
}

func (gui *Gui) emptyText(p *listPanel) string {
	switch {
	case gui.loading:
		return "loading…"
	case gui.loadErr != nil:
		return "error (see detail)"
	case p.view == prsView || p.view == issuesView:
		return "none" + gui.filterSuffix(p) + ", f: filter"
	default:
		return "none"
	}
}

// Detail pane.

func (gui *Gui) detailTitle() string {
	if gui.diffFor != 0 {
		return fmt.Sprintf("Diff #%d · %s", gui.diffFor, gui.pagerNameAt(gui.diffPager))
	}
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
	key := gui.detailKeyNow()
	if key != gui.detailKey {
		gui.detailKey = key
		gui.task = 0
		v.SetOrigin(0, 0)
	}
	v.SetContent(gui.detailText())
}

// detailKeyNow names what the detail pane shows right now.
func (gui *Gui) detailKeyNow() string {
	if gui.diffFor != 0 {
		return fmt.Sprintf("diff#%d", gui.diffFor)
	}
	if it, ok := gui.currentItem(); ok {
		return it.key()
	}
	key := gui.lastList.view
	if pr, ok := gui.selectedPR(); ok && key == checksView {
		key += fmt.Sprintf("#%d/%d", pr.Number, gui.list(checksView).selected)
	}
	return key
}

func (gui *Gui) detailText() string {
	if gui.loadErr != nil {
		return red("Could not load data from gh:") + "\n\n" + gui.loadErr.Error() + "\n\n" +
			dim("Check `gh auth status` and that this directory is a GitHub repository\n(or pass -R owner/name). Press r to retry.")
	}
	if gui.data.Repo.Name == "" {
		return dim("Loading from gh…")
	}
	if gui.diffFor != 0 {
		return gui.diffShown
	}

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
		line("%s   %d open, %d loaded", dim("pull reqs"), countPRs(gui.data.PRs, model.StateOpen), len(gui.data.PRs))
		line("%s      %d open, %d loaded", dim("issues"), countIssues(gui.data.Issues, model.StateOpen), len(gui.data.Issues))
		line("%s         %s", dim("url"), blue(r.URL))
		if b := gui.localBranch(); b != "" {
			line("%s       %s on %s", dim("local"), gui.local.Dir, green(b))
		}

	case prsView:
		pr, ok := gui.selectedPR()
		if !ok {
			return dim("No pull request selected.")
		}
		line("%s %s", cyan(fmt.Sprintf("#%d", pr.Number)), bold(pr.Title))
		line("")
		line("%s   %s by %s, updated %s ago", dim("state"), prState(pr), blue(pr.Author), ago(pr.UpdatedAt))
		branch := pr.HeadRef
		if pr.HeadRef == gui.localBranch() {
			branch += green(" (checked out)")
		}
		line("%s  %s ← %s", dim("branch"), pr.BaseRef, branch)
		line("%s  %s", dim("review"), review(pr.ReviewDecision))
		line("%s  %s", dim("checks"), checkWord(pr.ChecksState()))
		line("%s  %s %s in %d files", dim("change"), green(fmt.Sprintf("+%d", pr.Additions)), red(fmt.Sprintf("-%d", pr.Deletions)), pr.ChangedFiles)
		if len(pr.Labels) > 0 {
			line("%s  %s", dim("labels"), labels(pr.Labels))
		}
		line("%s     %s", dim("url"), blue(pr.URL))
		line("")
		gui.bodyStart = strings.Count(b.String(), "\n")
		b.WriteString(markdown(pr.Body, gui.markedLine()))

	case issuesView:
		is, ok := gui.selectedIssue()
		if !ok {
			return dim("No issue selected.")
		}
		line("%s %s", cyan(fmt.Sprintf("#%d", is.Number)), bold(is.Title))
		line("")
		line("%s     %s by %s, updated %s ago", dim("state"), issueState(is), blue(is.Author), ago(is.UpdatedAt))
		line("%s  %d", dim("comments"), is.Comments)
		if len(is.Labels) > 0 {
			line("%s    %s", dim("labels"), labels(is.Labels))
		}
		line("%s       %s", dim("url"), blue(is.URL))
		line("")
		gui.bodyStart = strings.Count(b.String(), "\n")
		b.WriteString(markdown(is.Body, gui.markedLine()))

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
		line("%s  %s", dim("duration"), c.Duration.Round(time.Second))
		line("%s        %s", dim("pr"), cyan(fmt.Sprintf("#%d", pr.Number)))
		if c.URL != "" {
			line("%s       %s", dim("url"), blue(c.URL))
		}
	}
	return b.String()
}

func countPRs(prs []model.PullRequest, s model.State) int {
	n := 0
	for _, pr := range prs {
		if pr.State == s {
			n++
		}
	}
	return n
}

func countIssues(issues []model.Issue, s model.State) int {
	n := 0
	for _, is := range issues {
		if is.State == s {
			n++
		}
	}
	return n
}

// markdown gives a light touch of color to Markdown text. A real renderer
// can replace it later. Checkboxes come from the tasks package so what
// shows as a checkbox is exactly what can be toggled; mark is the body line
// of the selected one, or -1.
func markdown(s string, mark int) string {
	var b strings.Builder
	inCode := false
	s = strings.ReplaceAll(s, "\r", "") // GitHub bodies often use CRLF
	boxes := map[int]tasks.Task{}
	for _, t := range tasks.Parse(s) {
		boxes[t.Line] = t
	}
	for i, l := range strings.Split(s, "\n") {
		trimmed := strings.TrimSpace(l)
		if t, ok := boxes[i]; ok {
			indent := l[:len(l)-len(strings.TrimLeft(l, " \t"))]
			box, text := dim("○"), t.Text
			if t.Done {
				box = green("✓")
			}
			prefix := "  "
			if i == mark {
				prefix, text = yellow("▸ "), bold(text)
			}
			b.WriteString(indent + prefix + box + " " + text + "\n")
			continue
		}
		switch {
		case strings.HasPrefix(trimmed, "```"):
			inCode = !inCode
			b.WriteString(dim(l))
		case inCode:
			b.WriteString(yellow("  " + l))
		case strings.HasPrefix(trimmed, "#"):
			b.WriteString(bold(cyan(strings.TrimLeft(trimmed, "# "))))
		case strings.HasPrefix(trimmed, "- "):
			b.WriteString("  • " + trimmed[2:])
		default:
			b.WriteString(l)
		}
		b.WriteString("\n")
	}
	return b.String()
}
