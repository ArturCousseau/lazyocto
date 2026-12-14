package gui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jesseduffield/gocui"

	"github.com/ArturCousseau/lazyocto/internal/model"
)

// checkoutTimeout bounds gh pr checkout, which fetches from GitHub.
const checkoutTimeout = 2 * time.Minute

// checkout asks to check out the selected pull request in the local clone.
// It reads the clone's state fresh, since it may have changed outside
// lazyocto.
func (gui *Gui) checkout() error {
	pr, ok := gui.selectedPR()
	if gui.lastList.view != prsView || !ok {
		gui.status = dim("select a pull request to check out")
		return nil
	}
	if gui.opts.Checkout == nil || gui.opts.Local == nil {
		gui.status = yellow("checkout is not available")
		return nil
	}
	gui.status = yellow("checking the local clone…")
	go func() {
		loc, err := gui.opts.Local(context.Background())
		gui.g.Update(func(*gocui.Gui) error {
			if err == nil {
				gui.local = &loc
				gui.renderList(gui.list(repoView))
			}
			return gui.askCheckout(pr, loc, err)
		})
	}()
	return nil
}

func (gui *Gui) askCheckout(pr model.PullRequest, loc model.Local, err error) error {
	want := gui.data.Repo.FullName()
	switch {
	case err != nil:
		gui.status = red("checkout: " + err.Error())
	case !strings.EqualFold(loc.Repo, want):
		gui.status = yellow(fmt.Sprintf("checkout needs a clone of %s; this directory is %s", want, loc.Repo))
	case loc.Branch == pr.HeadRef:
		gui.status = dim("already on " + loc.Branch)
	case len(loc.Dirty) > 0:
		gui.status = red(fmt.Sprintf("%d %s with uncommitted changes in %s; commit or stash first",
			len(loc.Dirty), plural(len(loc.Dirty), "file"), loc.Dir))
	default:
		text := fmt.Sprintf("Check out pull request #%d?\n\n  %s → %s\n  in %s", pr.Number, loc.Branch, pr.HeadRef, loc.Dir)
		return gui.ask(text, func() error { return gui.runCheckout(pr) }, nil)
	}
	return nil
}

func (gui *Gui) runCheckout(pr model.PullRequest) error {
	gui.status = yellow(fmt.Sprintf("checking out #%d…", pr.Number))
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), checkoutTimeout)
		defer cancel()
		err := gui.opts.Checkout(ctx, pr.Number)
		loc, locErr := gui.opts.Local(ctx)
		gui.g.Update(func(*gocui.Gui) error {
			if locErr == nil {
				gui.local = &loc
			}
			gui.renderAll()
			switch {
			case err != nil && strings.Contains(err.Error(), "couldn't find remote ref") && pr.State != model.StateOpen:
				gui.status = red(fmt.Sprintf("checkout: the branch of #%d (%s) no longer exists on GitHub", pr.Number, pr.HeadRef))
				return nil
			case err != nil:
				gui.status = red("checkout: " + err.Error())
				return nil
			}
			gui.status = green(fmt.Sprintf("checked out #%d, now on %s", pr.Number, loc.Branch))
			return nil
		})
	}()
	return nil
}

// localBranch is the current branch of the clone when it belongs to the
// repository on screen, or "".
func (gui *Gui) localBranch() string {
	if gui.local == nil || !strings.EqualFold(gui.local.Repo, gui.data.Repo.FullName()) {
		return ""
	}
	return gui.local.Branch
}
