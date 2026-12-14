package gui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jesseduffield/gocui"

	"github.com/ArturCousseau/lazyocto/internal/model"
	"github.com/ArturCousseau/lazyocto/internal/tasks"
)

// item is the pull request or issue whose body the detail pane shows.
type item struct {
	kind   model.Kind
	number int
	body   string
}

func (it item) key() string { return fmt.Sprintf("%s#%d", it.kind, it.number) }

// currentItem returns the item in the detail pane, if it is a pull request
// or issue description (not a diff, check or the repository).
func (gui *Gui) currentItem() (item, bool) {
	if gui.diffFor != 0 {
		return item{}, false
	}
	switch gui.lastList.view {
	case prsView:
		if pr, ok := gui.selectedPR(); ok {
			return item{model.KindPR, pr.Number, pr.Body}, true
		}
	case issuesView:
		if is, ok := gui.selectedIssue(); ok {
			return item{model.KindIssue, is.Number, is.Body}, true
		}
	}
	return item{}, false
}

// currentTasks returns the checkboxes of the item in the detail pane.
func (gui *Gui) currentTasks() []tasks.Task {
	it, ok := gui.currentItem()
	if !ok {
		return nil
	}
	return tasks.Parse(it.body)
}

// markedLine is the body line of the selected task, shown with a marker
// while the detail pane has focus; -1 when there is none.
func (gui *Gui) markedLine() int {
	ts := gui.currentTasks()
	if gui.current() != detailView || len(ts) == 0 {
		return -1
	}
	return ts[min(gui.task, len(ts)-1)].Line
}

// moveTask selects the next (+1) or previous (-1) task and scrolls to it.
func (gui *Gui) moveTask(step int) error {
	ts := gui.currentTasks()
	if len(ts) == 0 {
		gui.status = dim("no checkboxes here")
		return nil
	}
	gui.task = (min(gui.task, len(ts)-1) + step + len(ts)) % len(ts)
	gui.renderDetail()
	gui.scrollToBodyLine(ts[gui.task].Line)
	return nil
}

// scrollToBodyLine scrolls the detail pane so a body line is in view. The
// pane wraps long lines and gocui does not expose where a buffer line
// lands, so the row is estimated from line widths.
func (gui *Gui) scrollToBodyLine(line int) {
	v, err := gui.g.View(detailView)
	if err != nil {
		return
	}
	width := max(v.InnerWidth(), 1)
	row := 0
	for _, l := range v.BufferLines()[:min(gui.bodyStart+line, len(v.BufferLines()))] {
		row += max(1, (visibleLen(l)+width-1)/width)
	}
	if oy := v.OriginY(); row < oy || row >= oy+v.InnerHeight() {
		v.SetOrigin(0, max(row-v.InnerHeight()/3, 0))
	}
}

// toggleTask asks to flip the selected checkbox, then writes it to GitHub.
func (gui *Gui) toggleTask() error {
	it, ok := gui.currentItem()
	ts := gui.currentTasks()
	if !ok || len(ts) == 0 {
		gui.status = dim("no checkboxes here")
		return nil
	}
	if gui.opts.SetBody == nil || gui.opts.Body == nil {
		gui.status = yellow("editing is not available")
		return nil
	}
	t := ts[min(gui.task, len(ts)-1)]
	verb := "Mark as done"
	if t.Done {
		verb = "Mark as not done"
	}
	text := t.Text
	if text == "" {
		text = "(empty item)"
	}
	toggle := func(fresh string) (string, error) { return tasks.Toggle(fresh, t.Line) }
	return gui.ask(fmt.Sprintf("%s in %s #%d?\n\n  %s", verb, kindName(it.kind), it.number, text),
		func() error { return gui.saveBody(it, toggle, "") }, nil)
}

func kindName(k model.Kind) string {
	if k == model.KindPR {
		return "pull request"
	}
	return "issue"
}

// saveBody re-reads the body from GitHub and only writes change(body) when
// it still matches what lazyocto showed, so edits made elsewhere are not
// lost. keep is a file holding the user's text: removed after a save,
// named in the error otherwise.
func (gui *Gui) saveBody(it item, change func(fresh string) (string, error), keep string) error {
	gui.status = yellow(fmt.Sprintf("saving #%d…", it.number))
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
		defer cancel()
		err := func() error {
			fresh, err := gui.opts.Body(ctx, it.kind, it.number)
			if err != nil {
				return err
			}
			if fresh != it.body {
				return errChanged
			}
			body, err := change(fresh)
			if err != nil {
				return err
			}
			if err := gui.opts.SetBody(ctx, it.kind, it.number, body); err != nil {
				return err
			}
			it.body = body
			return nil
		}()
		gui.g.Update(func(*gocui.Gui) error {
			kept := ""
			if err != nil && keep != "" {
				kept = "; your text is in " + keep
			}
			switch {
			case errors.Is(err, errChanged):
				gui.status = red(fmt.Sprintf("#%d was edited elsewhere; reloaded, try again%s", it.number, kept))
				gui.reload()
			case err != nil:
				gui.status = red("save: " + err.Error() + kept)
			default:
				if keep != "" {
					_ = os.Remove(keep)
				}
				gui.setBody(it)
				gui.renderDetail()
				gui.status = green(fmt.Sprintf("saved #%d", it.number))
			}
			return nil
		})
	}()
	return nil
}

var errChanged = errors.New("body changed on GitHub")

// writeTimeout bounds a save, so a stuck gh shows up as an error instead
// of a status that never clears.
const writeTimeout = time.Minute

// setBody updates the local copy after a successful write.
func (gui *Gui) setBody(it item) {
	switch it.kind {
	case model.KindPR:
		for i := range gui.data.PRs {
			if gui.data.PRs[i].Number == it.number {
				gui.data.PRs[i].Body = it.body
			}
		}
	case model.KindIssue:
		for i := range gui.data.Issues {
			if gui.data.Issues[i].Number == it.number {
				gui.data.Issues[i].Body = it.body
			}
		}
	}
}
