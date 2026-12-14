package gui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jesseduffield/gocui"

	"github.com/ArturCousseau/lazyocto/internal/fake"
	"github.com/ArturCousseau/lazyocto/internal/model"
)

// harness runs a headless UI on a fake remote. do runs f on the UI
// goroutine and waits for it; waitFor polls a condition there.
//
// All tests share one UI: gocui keeps the headless screen in a package
// variable, so a second UI races with the first one's event goroutine.
type harness struct {
	t      *testing.T
	gui    *Gui
	remote *fake.Remote
}

// withHarness gives each subtest the shared UI with a fresh remote,
// reloaded and with no popup or diff left from the previous subtest.
func withHarness(t *testing.T, tests map[string]func(*harness)) {
	g, err := gocui.NewGui(gocui.NewGuiOpts{OutputMode: gocui.OutputTrue, Headless: true, Width: 140, Height: 45})
	if err != nil {
		t.Fatal(err)
	}
	h := &harness{t: t, remote: fake.NewRemote()}
	h.gui, err = newGui(g, Options{
		Load: func(ctx context.Context) (model.Data, error) { return h.remote.Load(ctx) },
		Diff: fake.Diff,
		Body: func(ctx context.Context, k model.Kind, n int) (string, error) { return h.remote.Body(ctx, k, n) },
		SetBody: func(ctx context.Context, k model.Kind, n int, b string) error {
			return h.remote.SetBody(ctx, k, n, b)
		},
		Local:    func(ctx context.Context) (model.Local, error) { return h.remote.Local(ctx) },
		Checkout: func(ctx context.Context, n int) error { return h.remote.Checkout(ctx, n) },
	})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { _ = g.MainLoop(); close(done) }()
	defer func() {
		g.Update(func(*gocui.Gui) error { return gocui.ErrQuit })
		<-done
		g.Close()
	}()
	h.waitFor("first load", func() bool { return !h.gui.loading && h.gui.data.Repo.Name != "" })

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			h.t = t
			h.remote = fake.NewRemote()
			h.do(func() error {
				if h.gui.confirm != nil {
					if err := h.gui.closeConfirm(false); err != nil {
						return err
					}
				}
				h.gui.reload()
				return nil
			})
			h.waitFor("reload", func() bool { return !h.gui.loading })
			test(h)
		})
	}
}

func (h *harness) do(f func() error) {
	h.t.Helper()
	errc := make(chan error, 1)
	h.gui.g.Update(func(*gocui.Gui) error { errc <- f(); return nil })
	select {
	case err := <-errc:
		if err != nil {
			h.t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		h.t.Fatal("UI did not run the action")
	}
}

func (h *harness) waitFor(what string, cond func() bool) {
	h.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		ok := false
		h.do(func() error { ok = cond(); return nil })
		if ok {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	h.t.Fatalf("timed out waiting for %s", what)
}

// selectIssue focuses the issues panel and selects issue n.
func (h *harness) selectIssue(n int) {
	h.do(func() error {
		if err := h.gui.focus(issuesView); err != nil {
			return err
		}
		for i, is := range h.gui.issues() {
			if is.Number == n {
				h.gui.selectRow(h.gui.list(issuesView), i)
			}
		}
		return h.gui.focus(detailView)
	})
}

func (h *harness) remoteBody(n int) string {
	b, err := h.remote.Body(context.Background(), model.KindIssue, n)
	if err != nil {
		h.t.Fatal(err)
	}
	return b
}

func TestCheckboxes(t *testing.T) {
	withHarness(t, map[string]func(*harness){
		"saves":                         toggleSaves,
		"cancel":                        toggleCancel,
		"refuses when edited elsewhere": toggleRefusesWhenEditedElsewhere,
		"status stays visible":          statusStaysVisible,
		"edit saves":                    editSaves,
		"edit unchanged":                editUnchanged,
		"edit cancel":                   editCancel,
		"edit conflict keeps text":      editConflictKeepsText,
		"checkout switches branch":      checkoutSwitchesBranch,
		"checkout refuses dirty tree":   checkoutRefusesDirty,
		"checkout refuses other repo":   checkoutRefusesOtherRepo,
		"checkout already there":        checkoutAlreadyThere,
	})
}

// The key list of the detail pane is wider than the screen; the status
// must not be pushed out of sight by it.
func statusStaysVisible(h *harness) {
	h.selectIssue(80)
	h.do(func() error {
		h.gui.status = "saving #80…"
		return nil
	})
	h.waitFor("status in the bottom bar", func() bool {
		v, err := h.gui.g.View(optionsView)
		if err != nil {
			return false
		}
		line := strings.SplitN(v.Buffer(), "\n", 2)[0]
		// The bar is cut at the screen width, so the status must lead.
		return strings.HasPrefix(line, "saving #80…")
	})
}

func toggleSaves(h *harness) {
	t := h.t
	h.selectIssue(80)

	// Second checkbox: "- [ ] Scheduler".
	h.do(func() error { return h.gui.moveTask(1) })
	h.do(func() error {
		v, _ := h.gui.g.View(detailView)
		if !strings.Contains(v.Buffer(), "▸ ○ Scheduler") {
			t.Errorf("selected checkbox not marked:\n%s", v.Buffer())
		}
		return nil
	})
	h.do(func() error { return h.gui.toggleTask() })
	h.do(func() error {
		if h.gui.confirm == nil || !strings.Contains(h.gui.confirm.text, "Scheduler") {
			t.Fatalf("want a confirmation about Scheduler, got %+v", h.gui.confirm)
		}
		return nil
	})
	if strings.Contains(h.remoteBody(80), "- [x] Scheduler") {
		t.Fatal("saved before confirming")
	}

	h.do(func() error { return h.gui.closeConfirm(true) })
	h.waitFor("saved", func() bool { return strings.Contains(plain(h.gui.status), "saved #80") })

	if got := h.remoteBody(80); !strings.Contains(got, "- [x] Scheduler") || !strings.Contains(got, "- [ ] Notification settings") {
		t.Errorf("remote body:\n%s", got)
	}
	h.do(func() error {
		if is, _ := h.gui.selectedIssue(); !strings.Contains(is.Body, "- [x] Scheduler") {
			t.Errorf("local body not updated:\n%s", is.Body)
		}
		return nil
	})
}

func toggleCancel(h *harness) {
	t := h.t
	h.selectIssue(80)
	before := h.remoteBody(80)

	h.do(func() error { return h.gui.toggleTask() })
	h.do(func() error { return h.gui.closeConfirm(false) })
	h.do(func() error {
		if h.gui.confirm != nil || h.gui.current() != detailView {
			t.Errorf("popup should close and focus go back, current=%s", h.gui.current())
		}
		return nil
	})
	if h.remoteBody(80) != before {
		t.Error("body changed after cancel")
	}
}

func toggleRefusesWhenEditedElsewhere(h *harness) {
	t := h.t
	h.selectIssue(80)

	edited := h.remoteBody(80) + "\n- [ ] added on GitHub"
	if err := h.remote.SetBody(context.Background(), model.KindIssue, 80, edited); err != nil {
		t.Fatal(err)
	}

	h.do(func() error { return h.gui.toggleTask() })
	h.do(func() error { return h.gui.closeConfirm(true) })
	h.waitFor("conflict reported", func() bool { return strings.Contains(plain(h.gui.status), "edited elsewhere") })

	if h.remoteBody(80) != edited {
		t.Error("the edit made elsewhere was overwritten")
	}
	h.waitFor("reloaded", func() bool {
		is, _ := h.gui.selectedIssue()
		return strings.Contains(is.Body, "added on GitHub")
	})
}
