package gui

import (
	"context"
	"strings"

	"github.com/ArturCousseau/lazyocto/internal/model"
)

// selectPR focuses the pull request panel and selects pull request n.
func (h *harness) selectPR(n int) {
	h.do(func() error {
		if err := h.gui.focus(prsView); err != nil {
			return err
		}
		for i, pr := range h.gui.prs() {
			if pr.Number == n {
				h.gui.selectRow(h.gui.list(prsView), i)
			}
		}
		return nil
	})
}

func (h *harness) localBranch() string {
	loc, err := h.remote.Local(context.Background())
	if err != nil {
		h.t.Fatal(err)
	}
	return loc.Branch
}

func checkoutSwitchesBranch(h *harness) {
	t := h.t
	h.selectPR(87)
	h.do(func() error { return h.gui.checkout() })
	h.waitFor("confirmation", func() bool { return h.gui.confirm != nil })
	h.do(func() error {
		if text := plain(h.gui.confirm.text); !strings.Contains(text, "main → feat/watering-reminders") {
			t.Errorf("confirmation text: %q", text)
		}
		return nil
	})
	if h.localBranch() != "main" {
		t.Fatal("checked out before confirming")
	}
	h.do(func() error { return h.gui.closeConfirm(true) })
	h.waitFor("checked out", func() bool { return strings.Contains(plain(h.gui.status), "now on feat/watering-reminders") })

	if got := h.localBranch(); got != "feat/watering-reminders" {
		t.Errorf("local branch = %q", got)
	}
	h.do(func() error {
		v, _ := h.gui.g.View(repoView)
		if !strings.Contains(v.Buffer(), "on feat/watering-reminders") {
			t.Errorf("repo panel: %q", v.Buffer())
		}
		return nil
	})
}

// refuses runs a checkout that must stop with a status containing want,
// without a popup and without touching the clone.
func refuses(h *harness, loc model.Local, pr int, want string) {
	h.remote.SetLocal(loc)
	h.selectPR(pr)
	h.do(func() error { return h.gui.checkout() })
	h.waitFor(want, func() bool { return strings.Contains(plain(h.gui.status), want) })
	h.do(func() error {
		if h.gui.confirm != nil {
			h.t.Error("no popup expected")
		}
		return nil
	})
	if got := h.localBranch(); got != loc.Branch {
		h.t.Errorf("branch moved to %q", got)
	}
}

func checkoutRefusesDirty(h *harness) {
	refuses(h, model.Local{Dir: "/d", Repo: "acme/orchard", Branch: "main", Dirty: []string{"a.go", "b.go"}},
		87, "2 files with uncommitted changes")
}

func checkoutRefusesOtherRepo(h *harness) {
	refuses(h, model.Local{Dir: "/d", Repo: "someone/else", Branch: "main"},
		87, "checkout needs a clone of acme/orchard")
}

func checkoutAlreadyThere(h *harness) {
	refuses(h, model.Local{Dir: "/d", Repo: "acme/orchard", Branch: "feat/watering-reminders"},
		87, "already on feat/watering-reminders")
}
