package ext

import (
	"os"
	"strings"
	"testing"

	"github.com/ArturCousseau/lazyocto/internal/config"
)

const diff = "diff --git a/x b/x\n--- a/x\n+++ b/x\n@@ -1 +1 @@\n-a\n+b\n"

func TestRunCaptureStdin(t *testing.T) {
	out, err := RunCapture(config.Pager{Command: "cat"}, diff, 80)
	if err != nil {
		t.Fatal(err)
	}
	if out != diff {
		t.Errorf("got %q, want the diff back", out)
	}
}

func TestRunCaptureFile(t *testing.T) {
	// The file must exist while the command runs and hold the diff.
	out, err := RunCapture(config.Pager{Command: "cat {file}; echo {file}"}, diff, 80)
	if err != nil {
		t.Fatal(err)
	}
	body, path, _ := strings.Cut(out, "+b\n")
	if body+"+b\n" != diff {
		t.Errorf("file content: got %q", body)
	}
	path = strings.TrimSpace(path)
	if !strings.Contains(path, "lazyocto-") {
		t.Errorf("unexpected temp path %q", path)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("temp file %s should be removed, stat err = %v", path, err)
	}
}

func TestRunCaptureColumns(t *testing.T) {
	out, err := RunCapture(config.Pager{Command: "echo $COLUMNS"}, diff, 123)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out) != "123" {
		t.Errorf("COLUMNS = %q, want 123", out)
	}
}

func TestRunCaptureError(t *testing.T) {
	_, err := RunCapture(config.Pager{Command: "echo boom >&2; exit 3"}, diff, 80)
	if err == nil {
		t.Fatal("want error")
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Errorf("error %q should carry stderr", err)
	}
}

func TestShellQuote(t *testing.T) {
	cases := map[string]string{
		"/tmp/a.patch":    "'/tmp/a.patch'",
		"/tmp/it's.patch": `'/tmp/it'\''s.patch'`,
		"/tmp/a b.patch":  "'/tmp/a b.patch'",
	}
	for in, want := range cases {
		if got := shellQuote(in); got != want {
			t.Errorf("shellQuote(%q) = %q, want %q", in, got, want)
		}
	}
}
