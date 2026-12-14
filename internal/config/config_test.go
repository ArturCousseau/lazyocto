package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParsePagers(t *testing.T) {
	cfg, err := Parse([]byte(`
diff:
  pagers:
    - command: delta --paging=never
    - command: hunk patch {file}
      interactive: true
`))
	if err != nil {
		t.Fatal(err)
	}
	want := []Pager{
		{Command: "delta --paging=never"},
		{Command: "hunk patch {file}", Interactive: true},
	}
	if !reflect.DeepEqual(cfg.Diff.Pagers, want) {
		t.Errorf("got %+v, want %+v", cfg.Diff.Pagers, want)
	}
}

func TestParseRejectsEmptyCommand(t *testing.T) {
	_, err := Parse([]byte("diff:\n  pagers:\n    - interactive: true\n"))
	if err == nil {
		t.Fatal("want error for a pager without command")
	}
}

func TestParseRejectsBadYAML(t *testing.T) {
	if _, err := Parse([]byte("diff: [")); err == nil {
		t.Fatal("want error for broken YAML")
	}
}

// No pagers configured: Hunk when it is in PATH, otherwise none (the GUI
// then has only the built-in viewer).
func TestDefaultPagers(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)

	cfg, err := Parse(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Diff.Pagers) != 0 {
		t.Errorf("without hunk: got %+v, want none", cfg.Diff.Pagers)
	}

	if err := os.WriteFile(filepath.Join(bin, "hunk"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg, err = Parse(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []Pager{{Command: "hunk patch {file}", Interactive: true}}
	if !reflect.DeepEqual(cfg.Diff.Pagers, want) {
		t.Errorf("with hunk: got %+v, want %+v", cfg.Diff.Pagers, want)
	}
}

func TestPathFollowsXDG(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/xdg")
	got, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	if want := "/tmp/xdg/lazyocto/config.yml"; got != want {
		t.Errorf("Path() = %q, want %q", got, want)
	}

	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "/home/someone")
	got, err = Path()
	if err != nil {
		t.Fatal(err)
	}
	if want := "/home/someone/.config/lazyocto/config.yml"; got != want {
		t.Errorf("Path() = %q, want %q", got, want)
	}
}

func TestLoadMissingFile(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Diff.Pagers) != 0 {
		t.Errorf("got %+v, want defaults", cfg.Diff.Pagers)
	}
}

func TestLoadReportsPath(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	path := filepath.Join(dir, "lazyocto", "config.yml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("diff: ["), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load()
	if err == nil {
		t.Fatal("want error")
	}
	if got := err.Error(); len(got) < len(path) || got[:len(path)] != path {
		t.Errorf("error %q should start with the file path", got)
	}
}
