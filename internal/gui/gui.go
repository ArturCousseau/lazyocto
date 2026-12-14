// Package gui draws the lazygit-style layout: stacked list panels on the
// left, a detail pane on the right and a keybindings bar at the bottom.
package gui

import (
	"context"
	"errors"

	"github.com/jesseduffield/gocui"

	"github.com/ArturCousseau/lazyocto/internal/config"
	"github.com/ArturCousseau/lazyocto/internal/model"
)

// View names.
const (
	repoView    = "repo"
	prsView     = "prs"
	issuesView  = "issues"
	checksView  = "checks"
	detailView  = "detail"
	optionsView = "options"
)

// listPanel is one of the numbered panels on the left.
type listPanel struct {
	view     string
	title    string
	key      rune
	selected int
	rows     func() []string
}

// Options configure Run.
type Options struct {
	// Load fetches the data. It runs off the UI goroutine, at start and on
	// every refresh.
	Load func(context.Context) (model.Data, error)
	// Diff returns the unified diff of a pull request.
	Diff func(ctx context.Context, number int) (string, error)
	// Body reads the current body of a pull request or issue and SetBody
	// replaces it. Nil disables editing.
	Body    func(ctx context.Context, kind model.Kind, number int) (string, error)
	SetBody func(ctx context.Context, kind model.Kind, number int, body string) error
	// Local reads the git clone lazyocto runs in and Checkout checks a pull
	// request out there. Nil disables checkout.
	Local    func(ctx context.Context) (model.Local, error)
	Checkout func(ctx context.Context, number int) error
	// Editor edits descriptions; an empty Command disables editing.
	Editor config.Editor
	// Pagers show diffs; the built-in viewer comes after them.
	Pagers []config.Pager
	// Label is shown at the right of the bottom bar, e.g. "fake data".
	Label string
}

// Gui holds the application state.
type Gui struct {
	g     *gocui.Gui
	opts  Options
	data  model.Data
	lists []*listPanel

	loading bool
	loadErr error

	// status is a one-off message for the right of the bottom bar. It is
	// cleared when the selection or focus changes.
	status string

	// diffFor is the pull request whose diff the detail pane shows instead
	// of its description; 0 when none. diffRaw is the last fetched diff,
	// kept so | can show it with another pager; diffShown is the output of
	// pager diffPager at diffWidth columns. diffPager may differ from pager
	// after an interactive pager ran.
	diffFor   int
	diffRaw   string
	diffShown string
	diffPager int
	diffWidth int
	pager     int // index into opts.Pagers; len(opts.Pagers) is built-in

	// task is the selected checkbox of the body in the detail pane, and
	// bodyStart the buffer line where that body begins.
	task      int
	bodyStart int
	// detailKey names what the detail pane shows, so scrolling and the
	// task selection reset only when that changes.
	detailKey string

	confirm *confirmation
	local   *model.Local // nil when unknown or not in a git clone
	editing bool         // a windowed editor is open

	// maximized gives the whole screen to the detail pane, borders and
	// bottom bar included, like lazygit's full screen mode.
	maximized bool

	// Indexes into prFilters and issueFilters.
	prFilter    int
	issueFilter int

	// lastList is the list panel whose selection the detail pane shows. It
	// stays put while the detail pane itself has focus.
	lastList *listPanel
	ready    bool
}

// Run starts the UI and blocks until the user quits.
func Run(opts Options) error {
	g, err := gocui.NewGui(gocui.NewGuiOpts{OutputMode: gocui.OutputTrue})
	if err != nil {
		return err
	}
	defer g.Close()

	if _, err := newGui(g, opts); err != nil {
		return err
	}
	err = g.MainLoop()
	if isErr(err, gocui.ErrQuit) {
		return nil
	}
	return err
}

// newGui sets up the views and keys on g; the caller runs the main loop.
func newGui(g *gocui.Gui, opts Options) (*Gui, error) {
	gui := &Gui{g: g, opts: opts}
	gui.lists = []*listPanel{
		{view: repoView, title: "Repo", key: '1', rows: gui.repoRows},
		{view: prsView, title: "Pull Requests", key: '2', rows: gui.prRows},
		{view: issuesView, title: "Issues", key: '3', rows: gui.issueRows},
		{view: checksView, title: "Checks", key: '4', rows: gui.checkRows},
	}
	gui.lastList = gui.lists[1]

	g.Mouse = true
	g.Highlight = true
	g.ShowListFooter = true
	g.SelFrameColor = gocui.ColorGreen
	g.SelFgColor = gocui.ColorGreen | gocui.AttrBold
	g.SetManagerFunc(gui.layout)
	g.ShouldHandleMouseEvent = func(v *gocui.View, _ gocui.Key) bool {
		return gui.confirm == nil || v.Name() == confirmView
	}

	if err := gui.bindKeys(); err != nil {
		return nil, err
	}
	return gui, nil
}

// isErr reports whether err is target. gocui wraps its sentinel errors with
// an old go-errors that has no Unwrap, so errors.Is cannot see through it.
func isErr(err, target error) bool {
	return err != nil && (errors.Is(err, target) || err.Error() == target.Error())
}

func (gui *Gui) list(view string) *listPanel {
	for _, p := range gui.lists {
		if p.view == view {
			return p
		}
	}
	return nil
}

var roundedFrame = []rune{'─', '│', '╭', '╮', '╰', '╯'}

// setView creates or moves a view and applies the shared look on creation.
func (gui *Gui) setView(name string, x0, y0, x1, y1 int) (*gocui.View, error) {
	v, err := gui.g.SetView(name, x0, y0, x1, y1, 0)
	if err != nil && !isErr(err, gocui.ErrUnknownView) {
		return nil, err
	}
	if err != nil {
		v.FrameRunes = roundedFrame
	}
	return v, nil
}

func (gui *Gui) layout(g *gocui.Gui) error {
	maxX, maxY := g.Size()

	leftW := min(max(maxX/3, 32), 72)
	if leftW > maxX-20 {
		leftW = maxX / 2
	}
	bottom := maxY - 2 // last row of the panels; maxY-1 is the options bar

	// Repo gets a single row; the rest is shared by weight.
	heights := []int{3}
	rest := bottom + 1 - 3
	weights := []int{4, 3, 2}
	total := 9
	used := 0
	for i, w := range weights {
		h := rest * w / total
		if i == len(weights)-1 {
			h = rest - used
		}
		heights = append(heights, max(h, 3))
		used += h
	}

	y := 0
	for i, p := range gui.lists {
		v, err := gui.setView(p.view, 0, y, leftW-1, y+heights[i]-1)
		if err != nil {
			return err
		}
		v.Title = "[" + string(p.key) + "] " + p.title + gui.filterSuffix(p)
		v.Highlight = true
		v.HighlightInactive = true
		v.SelBgColor = gocui.ColorBlue
		v.SelFgColor = gocui.ColorDefault | gocui.AttrBold
		v.InactiveViewSelBgColor = gocui.Get256Color(238)
		v.Footer = footer(p)
		v.Visible = !gui.maximized
		y += heights[i]
	}

	detailX := leftW
	if gui.maximized {
		detailX = 0
	}
	v, err := gui.setView(detailView, detailX, 0, maxX-1, bottom)
	if err != nil {
		return err
	}
	v.Title = "[0] " + gui.detailTitle()
	v.Wrap = true
	gui.refitDiff(v.InnerWidth())

	v, err = gui.setView(optionsView, -1, maxY-2, maxX, maxY)
	if err != nil {
		return err
	}
	v.Frame = false

	if !gui.ready {
		gui.ready = true
		for _, p := range gui.lists {
			gui.renderList(p)
		}
		gui.renderDetail()
		if err := gui.focus(prsView); err != nil {
			return err
		}
		gui.reload()
	}
	if err := gui.layoutConfirm(maxX, maxY); err != nil {
		return err
	}
	// Every frame, so the right-aligned part follows resizes and focus.
	gui.renderOptions()
	return nil
}

// footer shows "n of m" like lazygit.
func footer(p *listPanel) string {
	n := len(p.rows())
	if n == 0 {
		return ""
	}
	return itoa(p.selected+1) + " of " + itoa(n)
}

// reload fetches the data in the background and redraws when it arrives.
func (gui *Gui) reload() {
	if gui.loading {
		return
	}
	gui.loading = true
	gui.renderAll()
	go func() {
		var loc model.Local
		locErr := errors.New("no local clone")
		done := make(chan struct{})
		if gui.opts.Local != nil {
			go func() { loc, locErr = gui.opts.Local(context.Background()); close(done) }()
		} else {
			close(done)
		}
		data, err := gui.opts.Load(context.Background())
		<-done
		gui.g.Update(func(*gocui.Gui) error {
			gui.loading = false
			gui.loadErr = err
			if err == nil {
				gui.data = data
			}
			gui.local = nil
			if locErr == nil {
				gui.local = &loc
			}
			gui.renderAll()
			return nil
		})
	}()
}

func (gui *Gui) renderAll() {
	for _, p := range gui.lists {
		gui.renderList(p)
	}
	gui.renderDetail()
}
