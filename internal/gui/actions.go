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

func (gui *Gui) pagerName() string { return gui.pagerNameAt(gui.pager) }

func (gui *Gui) pagerNameAt(i int) string {
	if i >= len(gui.opts.Pagers) {
		return "built-in"
	}
	name, _, _ := strings.Cut(gui.opts.Pagers[i].Command, " ")
	return name
}

// capture renders gui.diffRaw with a non-interactive pager (or the built-in
// viewer) for a pane of the given width.
func (gui *Gui) capture(i, width int) (string, error) {
	if i >= len(gui.opts.Pagers) {
		return colorDiff(gui.diffRaw), nil
	}
	return ext.RunCapture(gui.opts.Pagers[i], gui.diffRaw, width)
}

// refitDiff renders the diff again when the detail pane changed width, so
// side-by-side output from tools like delta keeps fitting.
func (gui *Gui) refitDiff(width int) {
	if gui.diffFor == 0 || width == gui.diffWidth {
		return
	}
	gui.diffWidth = width
	if out, err := gui.capture(gui.diffPager, width); err == nil {
		gui.diffShown = out
		gui.renderDetail()
	}
}

// showDiff fetches the diff of the selected pull request and shows it with
// the current pager.
func (gui *Gui) showDiff() error {
	pr, ok := gui.selectedPR()
	if !ok || gui.opts.Diff == nil {
		return nil
	}
	gui.status = yellow(fmt.Sprintf("loading diff #%d…", pr.Number))
	go func() {
		diff, err := gui.opts.Diff(context.Background(), pr.Number)
		gui.g.Update(func(*gocui.Gui) error {
			switch {
			case err != nil:
				gui.status = red("diff: " + err.Error())
			case strings.TrimSpace(diff) == "":
				gui.status = yellow(fmt.Sprintf("#%d has an empty diff", pr.Number))
			default:
				gui.diffRaw = diff
				return gui.presentDiff(pr.Number)
			}
			return nil
		})
	}()
	return nil
}

// presentDiff shows gui.diffRaw with the current pager. Interactive pagers
// take over the terminal; the others fill the detail pane.
func (gui *Gui) presentDiff(number int) error {
	if gui.pager < len(gui.opts.Pagers) {
		if p := gui.opts.Pagers[gui.pager]; p.Interactive {
			gui.status = ""
			if err := gui.g.Suspend(); err != nil {
				return err
			}
			runErr := ext.RunInteractive(p, gui.diffRaw)
			if err := gui.g.Resume(); err != nil {
				return err
			}
			if runErr != nil {
				gui.status = red(gui.pagerName() + ": " + runErr.Error())
			}
			return nil
		}
	}
	width := 80
	if v, err := gui.g.View(detailView); err == nil {
		width = v.InnerWidth()
	}
	shown, err := gui.capture(gui.pager, width)
	if err != nil {
		gui.status = red(err.Error())
		return nil
	}
	gui.diffFor, gui.diffShown = number, shown
	gui.diffPager, gui.diffWidth = gui.pager, width
	gui.renderDetail()
	return gui.focus(detailView)
}

// cyclePager switches to the next pager. A diff showing in the detail pane
// is shown again right away with it; an interactive pager opens and, when
// it exits, the pane still holds the previous output.
func (gui *Gui) cyclePager() error {
	gui.pager = (gui.pager + 1) % (len(gui.opts.Pagers) + 1)
	if gui.diffFor != 0 {
		if err := gui.presentDiff(gui.diffFor); err != nil {
			return err
		}
	}
	if gui.status == "" {
		gui.status = dim("pager: " + gui.pagerName())
	}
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
