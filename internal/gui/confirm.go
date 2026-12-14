package gui

import (
	"strings"

	"github.com/jesseduffield/gocui"
)

const confirmView = "confirm"

// confirmation is an open yes/no popup. While it is open, only its keys
// and clicks work.
type confirmation struct {
	text  string
	yes   func() error
	no    func() // may be nil
	back  string // view to focus again when it closes
	ready bool
}

// ask opens a yes/no popup; yes runs only after the user confirms, no
// (when not nil) when they decline.
func (gui *Gui) ask(text string, yes func() error, no func()) error {
	gui.confirm = &confirmation{text: text, yes: yes, no: no, back: gui.current()}
	return nil
}

func (gui *Gui) closeConfirm(accepted bool) error {
	c := gui.confirm
	if c == nil {
		return nil
	}
	gui.confirm = nil
	if err := gui.g.DeleteView(confirmView); err != nil && !isErr(err, gocui.ErrUnknownView) {
		return err
	}
	if err := gui.focus(c.back); err != nil {
		return err
	}
	if accepted {
		return c.yes()
	}
	if c.no != nil {
		c.no()
	}
	return nil
}

// layoutConfirm draws the popup centered on the screen.
func (gui *Gui) layoutConfirm(maxX, maxY int) error {
	c := gui.confirm
	if c == nil {
		return nil
	}
	lines := strings.Split(c.text, "\n")
	w := 0
	for _, l := range lines {
		w = max(w, visibleLen(l))
	}
	w = min(max(w+4, 40), maxX-4)
	h := len(lines) + 2
	x0, y0 := (maxX-w)/2, (maxY-h)/2
	v, err := gui.setView(confirmView, x0, y0, x0+w, y0+h+1)
	if err != nil {
		return err
	}
	v.Title = "Confirm"
	v.Footer = "y: yes · n/esc: no"
	v.Wrap = true
	if !c.ready {
		c.ready = true
		v.SetContent(c.text)
		if _, err := gui.g.SetViewOnTop(confirmView); err != nil {
			return err
		}
		if _, err := gui.g.SetCurrentView(confirmView); err != nil {
			return err
		}
	}
	return nil
}
