package gui

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/ArturCousseau/lazyocto/internal/config"
	"github.com/ArturCousseau/lazyocto/internal/model"
)

func TestLineChanges(t *testing.T) {
	cases := []struct {
		a, b           string
		added, removed int
	}{
		{"a\nb\nc", "a\nb\nc", 0, 0},
		{"a\nb\nc", "a\nB\nc", 1, 1},
		{"a\nb", "a\nb\nc\nd", 2, 0},
		{"a\nb\nc", "c", 0, 2},
		{"a\r\nb", "a\nb", 0, 0},
	}
	for _, c := range cases {
		added, removed := lineChanges(c.a, c.b)
		if added != c.added || removed != c.removed {
			t.Errorf("lineChanges(%q, %q) = +%d -%d, want +%d -%d", c.a, c.b, added, removed, c.added, c.removed)
		}
	}
}

func TestKeepEnding(t *testing.T) {
	cases := []struct{ orig, edited, want string }{
		{"text", "text\n", "text"},
		{"text\n", "text\n", "text\n"},
		{"a\r\nb", "a\r\nb\r\n", "a\r\nb"},
		{"text", "text\n\n", "text\n"},
	}
	for _, c := range cases {
		if got := keepEnding(c.orig, c.edited); got != c.want {
			t.Errorf("keepEnding(%q, %q) = %q, want %q", c.orig, c.edited, got, c.want)
		}
	}
}

func useEditor(h *harness, command string) {
	f := false
	h.do(func() error {
		h.gui.opts.Editor = config.Editor{Command: command, Suspend: &f}
		return nil
	})
}

func editSaves(h *harness) {
	t := h.t
	h.selectIssue(80)
	useEditor(h, `printf '\nA new line.\n' >> {file}`)
	h.do(func() error { return h.gui.editBody() })
	h.waitFor("confirmation", func() bool { return h.gui.confirm != nil })
	h.do(func() error {
		if !strings.Contains(plain(h.gui.confirm.text), "+1 line, -0 lines") {
			t.Errorf("confirmation text: %q", plain(h.gui.confirm.text))
		}
		return h.gui.closeConfirm(true)
	})
	h.waitFor("saved", func() bool { return strings.Contains(plain(h.gui.status), "saved #80") })
	if got := h.remoteBody(80); !strings.HasSuffix(got, "- [ ] Docs\nA new line.") {
		t.Errorf("remote body ends with %q", got[max(len(got)-40, 0):])
	}
}

func editUnchanged(h *harness) {
	h.selectIssue(80)
	useEditor(h, "true")
	h.do(func() error { return h.gui.editBody() })
	h.waitFor("no changes", func() bool { return strings.Contains(plain(h.gui.status), "no changes") })
	h.do(func() error {
		if h.gui.confirm != nil {
			h.t.Error("no popup expected for an unchanged description")
		}
		return nil
	})
}

func editCancel(h *harness) {
	h.selectIssue(80)
	before := h.remoteBody(80)
	useEditor(h, `printf 'x' >> {file}`)
	h.do(func() error { return h.gui.editBody() })
	h.waitFor("confirmation", func() bool { return h.gui.confirm != nil })
	h.do(func() error { return h.gui.closeConfirm(false) })
	if h.remoteBody(80) != before {
		h.t.Error("body changed after cancel")
	}
}

// When the save is refused, the edited text must survive in its file.
func editConflictKeepsText(h *harness) {
	t := h.t
	h.selectIssue(80)
	useEditor(h, `printf 'MY EDIT' >> {file}`)
	h.do(func() error { return h.gui.editBody() })
	h.waitFor("confirmation", func() bool { return h.gui.confirm != nil })
	if err := h.remote.SetBody(context.Background(), model.KindIssue, 80, "changed on GitHub"); err != nil {
		t.Fatal(err)
	}
	h.do(func() error { return h.gui.closeConfirm(true) })
	h.waitFor("conflict", func() bool { return strings.Contains(plain(h.gui.status), "edited elsewhere") })

	var status string
	h.do(func() error { status = plain(h.gui.status); return nil })
	_, path, ok := strings.Cut(status, "your text is in ")
	if !ok {
		t.Fatalf("status should name the kept file: %q", status)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Remove(path) }()
	if !strings.HasSuffix(string(b), "MY EDIT") {
		t.Errorf("kept file holds %q", b)
	}
	if h.remoteBody(80) != "changed on GitHub" {
		t.Error("the edit made elsewhere was overwritten")
	}
}
