package ext

import (
	"os"
	"strings"
	"testing"

	"github.com/ArturCousseau/lazyocto/internal/config"
)

func TestEditorFor(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		suspend bool
	}{
		{"zed", "zed --wait", false},
		{"zed --wait", "zed --wait", false},
		{"/opt/homebrew/bin/code -n", "/opt/homebrew/bin/code --wait -n", false},
		{"mate", "mate -w", false},
		{"micro", "micro", true},
		{"vim -u NONE", "vim -u NONE", true},
		{"nano", "nano", true},
	}
	for _, c := range cases {
		got := editorFor(c.in)
		if got.Command != c.want || Suspends(got) != c.suspend {
			t.Errorf("editorFor(%q) = %q suspend=%v, want %q suspend=%v",
				c.in, got.Command, Suspends(got), c.want, c.suspend)
		}
	}
}

func TestDefaultEditorEnv(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // no gh, so its setting is skipped
	t.Setenv("GH_EDITOR", "")
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "micro")
	if got := DefaultEditor(); got.Command != "micro" || !Suspends(got) {
		t.Errorf("EDITOR=micro: got %+v", got)
	}
	t.Setenv("VISUAL", "code")
	if got := DefaultEditor(); got.Command != "code --wait" || Suspends(got) {
		t.Errorf("VISUAL=code: got %+v", got)
	}
	t.Setenv("GH_EDITOR", "vim")
	if got := DefaultEditor(); got.Command != "vim" {
		t.Errorf("GH_EDITOR=vim: got %+v", got)
	}
	t.Setenv("GH_EDITOR", "")
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	if got := DefaultEditor(); got.Command != "nano" {
		t.Errorf("nothing set: got %+v", got)
	}
}

func noSuspend(cmd string) config.Editor {
	f := false
	return config.Editor{Command: cmd, Suspend: &f}
}

func TestEdit(t *testing.T) {
	edited, path, err := Edit(noSuspend(`printf 'new' >> {file}`), "old ")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Remove(path) }()
	if edited != "old new" {
		t.Errorf("edited = %q", edited)
	}
	if !strings.HasSuffix(path, ".md") {
		t.Errorf("path %q should end in .md", path)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("the file should be kept for the caller: %v", err)
	}
}

func TestEditAppendsPath(t *testing.T) {
	// Without {file}, the path is the last argument.
	edited, path, err := Edit(noSuspend(`sh -c 'printf x >> "$0"'`), "")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Remove(path) }()
	if edited != "x" {
		t.Errorf("edited = %q", edited)
	}
}

func TestEditError(t *testing.T) {
	_, path, err := Edit(noSuspend("echo nope >&2; exit 1"), "text")
	if path != "" {
		defer func() { _ = os.Remove(path) }()
	}
	if err == nil || !strings.Contains(err.Error(), "nope") {
		t.Errorf("err = %v, want stderr in it", err)
	}
}
