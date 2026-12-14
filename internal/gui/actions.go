package gui

import (
	"context"
	"fmt"
	"strings"

	"github.com/jesseduffield/gocui"

	"github.com/ArturCousseau/lazyocto/internal/ext"
)

// selectedURL is the web page of whatever the detail pane shows.
func (gui *Gui) selectedURL() string {
	switch gui.lastList.view {
	case repoView:
		return gui.data.Repo.URL
	case prsView:
		if pr, ok := gui.selectedPR(); ok {
			return pr.URL
		}
	case issuesView:
		if is, ok := gui.selectedIssue(); ok {
			return is.URL
		}
	case checksView:
		pr, ok := gui.selectedPR()
		p := gui.list(checksView)
		if ok && p.selected < len(pr.Checks) {
			return pr.Checks[p.selected].URL
		}
	}
	return ""
}

func (gui *Gui) openInBrowser() error {
	url := gui.selectedURL()
	if url == "" {
		gui.status = yellow("nothing to open")
		return nil
	}
	if err := ext.OpenURL(url); err != nil {
		gui.status = red("open: " + err.Error())
		return nil
	}
	gui.status = dim("opened " + url)
	return nil
}

// showDiff fetches the diff of the selected pull request and opens it in
// Hunk, or in the detail pane when Hunk is not installed.
func (gui *Gui) showDiff() error {
	pr, ok := gui.selectedPR()
	if !ok || gui.opts.Diff == nil {
		return nil
	}
	gui.status = yellow(fmt.Sprintf("loading diff #%d…", pr.Number))
	go func() {
		diff, err := gui.opts.Diff(context.Background(), pr.Number)
		gui.g.Update(func(g *gocui.Gui) error {
			switch {
			case err != nil:
				gui.status = red("diff: " + err.Error())
			case strings.TrimSpace(diff) == "":
				gui.status = yellow(fmt.Sprintf("#%d has an empty diff", pr.Number))
			case ext.HasHunk():
				gui.status = ""
				if err := g.Suspend(); err != nil {
					return err
				}
				hunkErr := ext.Hunk(diff)
				if err := g.Resume(); err != nil {
					return err
				}
				if hunkErr != nil {
					gui.status = red("hunk: " + hunkErr.Error())
				}
			default:
				gui.diffFor, gui.diffText = pr.Number, diff
				gui.renderDetail()
				if err := gui.focus(detailView); err != nil {
					return err
				}
				gui.status = dim("hunk not found, showing the plain diff")
			}
			return nil
		})
	}()
	return nil
}

// colorDiff colors a unified diff for the detail pane.
func colorDiff(diff string) string {
	lines := strings.Split(strings.TrimRight(diff, "\n"), "\n")
	for i, l := range lines {
		switch {
		case strings.HasPrefix(l, "diff --git"), strings.HasPrefix(l, "+++"), strings.HasPrefix(l, "---"):
			lines[i] = bold(l)
		case strings.HasPrefix(l, "@@"):
			lines[i] = cyan(l)
		case strings.HasPrefix(l, "+"):
			lines[i] = green(l)
		case strings.HasPrefix(l, "-"):
			lines[i] = red(l)
		}
	}
	return strings.Join(lines, "\n")
}
