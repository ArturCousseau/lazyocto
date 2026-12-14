package gui

import (
	"fmt"
	"os"
	"strings"

	"github.com/jesseduffield/gocui"

	"github.com/ArturCousseau/lazyocto/internal/ext"
)

// editBody opens the description of the pull request or issue in the
// detail pane in the user's editor, then asks before saving the result.
func (gui *Gui) editBody() error {
	it, ok := gui.currentItem()
	if !ok {
		gui.status = dim("select a pull request or issue to edit its description")
		return nil
	}
	if gui.opts.SetBody == nil || gui.opts.Body == nil || gui.opts.Editor.Command == "" {
		gui.status = yellow("editing is not available")
		return nil
	}
	if gui.editing {
		gui.status = yellow("the editor is already open")
		return nil
	}

	if ext.Suspends(gui.opts.Editor) {
		if err := gui.g.Suspend(); err != nil {
			return err
		}
		edited, path, editErr := ext.Edit(gui.opts.Editor, it.body)
		if err := gui.g.Resume(); err != nil {
			return err
		}
		return gui.afterEdit(it, edited, path, editErr)
	}

	// A windowed editor: the UI stays up and the result arrives later.
	gui.editing = true
	gui.status = yellow(fmt.Sprintf("editing #%d; close the file in the editor to continue", it.number))
	go func() {
		edited, path, err := ext.Edit(gui.opts.Editor, it.body)
		gui.g.Update(func(*gocui.Gui) error {
			gui.editing = false
			return gui.afterEdit(it, edited, path, err)
		})
	}()
	return nil
}

// afterEdit asks to save an edited description, showing how many lines
// changed.
func (gui *Gui) afterEdit(it item, edited, path string, err error) error {
	discard := func() {
		if path != "" {
			_ = os.Remove(path)
		}
	}
	if err != nil {
		discard()
		gui.status = red("editor: " + err.Error())
		return nil
	}
	edited = keepEnding(it.body, edited)
	if edited == it.body {
		discard()
		gui.status = dim(fmt.Sprintf("#%d: no changes", it.number))
		return nil
	}
	added, removed := lineChanges(it.body, edited)
	text := fmt.Sprintf("Save the new description of %s #%d?\n\n  %s, %s",
		kindName(it.kind), it.number,
		green(fmt.Sprintf("+%d %s", added, plural(added, "line"))),
		red(fmt.Sprintf("-%d %s", removed, plural(removed, "line"))))
	replace := func(string) (string, error) { return edited, nil }
	return gui.ask(text, func() error { return gui.saveBody(it, replace, path) }, discard)
}

// keepEnding drops the final newline most editors add when the original
// had none, so saving an untouched file is not a change.
func keepEnding(orig, edited string) string {
	if strings.HasSuffix(orig, "\n") {
		return edited
	}
	edited = strings.TrimSuffix(edited, "\n")
	if !strings.HasSuffix(orig, "\r") {
		edited = strings.TrimSuffix(edited, "\r")
	}
	return edited
}

// lineChanges counts the lines added and removed between a and b, using
// the longest common subsequence of lines.
func lineChanges(a, b string) (added, removed int) {
	x := strings.Split(strings.ReplaceAll(a, "\r\n", "\n"), "\n")
	y := strings.Split(strings.ReplaceAll(b, "\r\n", "\n"), "\n")
	// lcs[i][j] is the LCS length of x[i:] and y[j:].
	lcs := make([][]int, len(x)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(y)+1)
	}
	for i := len(x) - 1; i >= 0; i-- {
		for j := len(y) - 1; j >= 0; j-- {
			if x[i] == y[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	common := lcs[0][0]
	return len(y) - common, len(x) - common
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}
