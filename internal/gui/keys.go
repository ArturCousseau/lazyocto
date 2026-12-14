package gui

import (
	"strings"

	"github.com/jesseduffield/gocui"
)

// focus moves the keyboard focus to a view and refreshes what depends on it.
func (gui *Gui) focus(view string) error {
	prev := gui.current()
	if _, err := gui.g.SetCurrentView(view); err != nil {
		return err
	}
	// The selected checkbox is only marked while the detail pane has focus.
	if prev != view && (prev == detailView || view == detailView) {
		defer gui.renderDetail()
	}
	gui.status = ""
	if view != detailView {
		gui.maximized = false
	}
	if p := gui.list(view); p != nil && p != gui.lastList {
		gui.lastList = p
		gui.diffFor = 0
		gui.renderDetail()
	}
	return nil
}

// selectRow changes the selection of a list panel.
func (gui *Gui) selectRow(p *listPanel, idx int) {
	n := len(p.rows())
	if n == 0 {
		return
	}
	p.selected = min(max(idx, 0), n-1)
	gui.status = ""
	gui.diffFor = 0
	gui.renderList(p)
	if p.view == prsView {
		checks := gui.list(checksView)
		checks.selected = 0
		gui.renderList(checks)
	}
	gui.renderDetail()
}

func (gui *Gui) current() string {
	if v := gui.g.CurrentView(); v != nil {
		return v.Name()
	}
	return ""
}

// toggleMaximized gives the whole screen to the detail pane, or gives the
// list panels back. Focusing a list panel also gives them back.
func (gui *Gui) toggleMaximized() error {
	if gui.maximized {
		gui.maximized = false
		return nil
	}
	if err := gui.focus(detailView); err != nil {
		return err
	}
	gui.maximized = true
	return nil
}

// cycleFilter moves to the next state filter of the PR or issue panel.
func (gui *Gui) cycleFilter() error {
	p := gui.list(gui.current())
	switch {
	case p == nil:
		return nil
	case p.view == prsView:
		gui.prFilter = (gui.prFilter + 1) % len(prFilters)
	case p.view == issuesView:
		gui.issueFilter = (gui.issueFilter + 1) % len(issueFilters)
	default:
		return nil
	}
	p.selected = 0
	if p.view == prsView {
		gui.list(checksView).selected = 0
	}
	gui.renderAll()
	return nil
}

// cycle moves focus to the next (+1) or previous (-1) list panel.
func (gui *Gui) cycle(step int) error {
	i := 0
	for j, p := range gui.lists {
		if p == gui.lastList {
			i = j
		}
	}
	n := len(gui.lists)
	return gui.focus(gui.lists[((i+step)%n+n)%n].view)
}

type binding struct {
	view    string
	keys    []any
	handler func() error
}

func (gui *Gui) bindKeys() error {
	moveBy := func(d int) func() error {
		return func() error {
			if p := gui.list(gui.current()); p != nil {
				gui.selectRow(p, p.selected+d)
			}
			return nil
		}
	}
	scrollDetail := func(d int) func() error {
		return func() error {
			v, err := gui.g.View(detailView)
			if err != nil {
				return err
			}
			if d < 0 {
				v.ScrollUp(-d)
			} else {
				v.ScrollDown(d)
			}
			return nil
		}
	}
	quit := func() error { return gocui.ErrQuit }

	bindings := []binding{
		{"", []any{'q', gocui.KeyCtrlC}, quit},
		{"", []any{'0'}, func() error { return gui.focus(detailView) }},
		{"", []any{'r'}, func() error { gui.reload(); return nil }},
		{"", []any{'o'}, gui.openInBrowser},
		{"", []any{'|'}, gui.cyclePager},
		{"", []any{'+'}, gui.toggleMaximized},
		{prsView, []any{gocui.KeyEnter}, gui.showDiff},
		{prsView, []any{'f'}, gui.cycleFilter},
		{issuesView, []any{'f'}, gui.cycleFilter},
		{"", []any{gocui.KeyPgdn}, scrollDetail(10)},
		{"", []any{gocui.KeyPgup}, scrollDetail(-10)},
		{detailView, []any{'j', gocui.KeyArrowDown}, scrollDetail(1)},
		{detailView, []any{'k', gocui.KeyArrowUp}, scrollDetail(-1)},
		{detailView, []any{gocui.KeyEsc, gocui.KeyTab}, func() error {
			if gui.diffFor != 0 {
				gui.diffFor = 0
				gui.renderDetail()
			}
			return gui.focus(gui.lastList.view)
		}},
	}
	for _, p := range gui.lists {
		bindings = append(bindings,
			binding{"", []any{p.key}, func() error { return gui.focus(p.view) }},
			binding{p.view, []any{'j', gocui.KeyArrowDown}, moveBy(1)},
			binding{p.view, []any{'k', gocui.KeyArrowUp}, moveBy(-1)},
			binding{p.view, []any{'g', gocui.KeyHome}, moveBy(-1 << 20)},
			binding{p.view, []any{'G', gocui.KeyEnd}, moveBy(1 << 20)},
			binding{p.view, []any{'l', gocui.KeyArrowRight, gocui.KeyTab}, func() error { return gui.cycle(1) }},
			binding{p.view, []any{'h', gocui.KeyArrowLeft, gocui.KeyBacktab}, func() error { return gui.cycle(-1) }},
		)
		if p.view != prsView {
			bindings = append(bindings, binding{p.view, []any{gocui.KeyEnter}, func() error { return gui.focus(detailView) }})
		}
	}
	bindings = append(bindings,
		binding{detailView, []any{']'}, func() error { return gui.moveTask(1) }},
		binding{detailView, []any{'['}, func() error { return gui.moveTask(-1) }},
		binding{detailView, []any{gocui.KeySpace}, gui.toggleTask},
		binding{detailView, []any{'e'}, gui.editBody},
		binding{prsView, []any{'e'}, gui.editBody},
		binding{prsView, []any{'c'}, gui.checkout},
		binding{detailView, []any{'c'}, gui.checkout},
		binding{issuesView, []any{'e'}, gui.editBody},
		binding{confirmView, []any{'y', gocui.KeyEnter}, func() error { return gui.closeConfirm(true) }},
		binding{confirmView, []any{'n', gocui.KeyEsc}, func() error { return gui.closeConfirm(false) }},
	)
	for _, b := range bindings {
		for _, k := range b.keys {
			h, view := b.handler, b.view
			handler := func(*gocui.Gui, *gocui.View) error {
				// A popup takes every key; global bindings would act behind it.
				if gui.confirm != nil && view != confirmView {
					return nil
				}
				return h()
			}
			if err := gui.g.SetKeybinding(b.view, k, gocui.ModNone, handler); err != nil {
				return err
			}
		}
	}

	return gui.bindMouse()
}

func (gui *Gui) bindMouse() error {
	for _, p := range gui.lists {
		err := gui.g.SetViewClickBinding(&gocui.ViewMouseBinding{
			ViewName: p.view,
			Key:      gocui.MouseLeft,
			Handler: func(opts gocui.ViewMouseBindingOpts) error {
				if err := gui.focus(p.view); err != nil {
					return err
				}
				// Clicks below the last row keep the old selection but
				// gocui already moved the cursor, so render again.
				if opts.Y < len(p.rows()) {
					gui.selectRow(p, opts.Y)
				} else {
					gui.renderList(p)
				}
				return nil
			},
		})
		if err != nil {
			return err
		}
	}
	err := gui.g.SetViewClickBinding(&gocui.ViewMouseBinding{
		ViewName: detailView,
		Key:      gocui.MouseLeft,
		Handler:  func(gocui.ViewMouseBindingOpts) error { return gui.focus(detailView) },
	})
	if err != nil {
		return err
	}

	// The wheel scrolls whatever view is under the pointer, focused or not.
	wheel := func(d int) func(*gocui.Gui, *gocui.View) error {
		return func(_ *gocui.Gui, v *gocui.View) error {
			if v == nil || v.Name() == optionsView {
				return nil
			}
			if d < 0 {
				v.ScrollUp(-d)
			} else {
				v.ScrollDown(d)
			}
			return nil
		}
	}
	if err := gui.g.SetKeybinding("", gocui.MouseWheelUp, gocui.ModNone, wheel(-3)); err != nil {
		return err
	}
	return gui.g.SetKeybinding("", gocui.MouseWheelDown, gocui.ModNone, wheel(3))
}

// renderOptions fills the bottom bar with the keys of the focused view.
func (gui *Gui) renderOptions() {
	v, err := gui.g.View(optionsView)
	if err != nil {
		return
	}
	type opt struct{ key, desc string }
	var opts []opt
	switch gui.current() {
	case confirmView:
		opts = []opt{{"y/enter", "yes"}, {"n/esc", "no"}}
	case detailView:
		if len(gui.currentTasks()) > 0 {
			opts = []opt{{"]/[", "next/prev checkbox"}, {"space", "toggle"}}
		}
		if _, ok := gui.currentItem(); ok {
			opts = append(opts, opt{"e", "edit"})
		}
		opts = append(opts, []opt{{"j/k", "scroll"}, {"pgup/pgdn", "page"}, {"esc", "back"}, {"+", "full screen"}, {"|", "pager"}, {"o", "open"}, {"1-4", "panels"}, {"r", "refresh"}, {"q", "quit"}}...)
	case prsView:
		opts = []opt{{"j/k", "select"}, {"enter", "diff"}, {"c", "checkout"}, {"e", "edit"}, {"|", "pager"}, {"+", "full screen"}, {"o", "open"}, {"f", "filter"}, {"tab", "next panel"}, {"1-4", "panels"}, {"r", "refresh"}, {"q", "quit"}}
	case issuesView:
		opts = []opt{{"j/k", "select"}, {"enter", "detail"}, {"e", "edit"}, {"o", "open"}, {"f", "filter"}, {"tab", "next panel"}, {"1-4", "panels"}, {"r", "refresh"}, {"q", "quit"}}
	default:
		opts = []opt{{"j/k", "select"}, {"enter", "detail"}, {"o", "open"}, {"tab", "next panel"}, {"1-4", "panels"}, {"r", "refresh"}, {"q", "quit"}}
	}
	parts := make([]string, len(opts))
	for i, o := range opts {
		parts[i] = o.desc + ": " + blue(o.key)
	}
	left := strings.Join(parts, " | ")
	// A status message goes first: the key list can be wider than the
	// screen and would push it out of sight.
	if gui.status != "" {
		left = gui.status + "  " + left
	}
	right := magenta(gui.opts.Label)
	switch {
	case gui.loading:
		right = yellow("loading…")
	case gui.loadErr != nil:
		right = red("error")
	case gui.opts.Label == "":
		right = dim(gui.data.Repo.FullName())
	}

	w := v.InnerWidth()
	pad := w - visibleLen(left) - visibleLen(right)
	if pad < 1 {
		v.SetContent(left) // no room for the right side
		return
	}
	v.SetContent(left + strings.Repeat(" ", pad) + right)
}

// visibleLen counts runes outside ANSI escape sequences.
func visibleLen(s string) int {
	n, esc := 0, false
	for _, r := range s {
		switch {
		case r == '\x1b':
			esc = true
		case esc:
			if r == 'm' {
				esc = false
			}
		default:
			n++
		}
	}
	return n
}
