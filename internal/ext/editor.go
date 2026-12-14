package ext

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ArturCousseau/lazyocto/internal/config"
)

// waitFlags lists editors with their own window and the flag that makes
// their command block until the file is closed.
var waitFlags = map[string]string{
	"zed":      "--wait",
	"code":     "--wait",
	"codium":   "--wait",
	"cursor":   "--wait",
	"windsurf": "--wait",
	"subl":     "--wait",
	"mate":     "-w",
}

// DefaultEditor picks the editor the way gh does: GH_EDITOR, gh's editor
// setting, VISUAL, EDITOR, then nano. A known windowed editor gets its
// wait flag and runs without suspending the UI, since without the flag
// it returns before the file is edited.
func DefaultEditor() config.Editor {
	cmd := os.Getenv("GH_EDITOR")
	if cmd == "" {
		if out, err := exec.Command("gh", "config", "get", "editor").Output(); err == nil {
			cmd = strings.TrimSpace(string(out))
		}
	}
	for _, env := range []string{"VISUAL", "EDITOR"} {
		if cmd == "" {
			cmd = os.Getenv(env)
		}
	}
	if cmd == "" {
		cmd = "nano"
	}
	return editorFor(cmd)
}

func editorFor(cmd string) config.Editor {
	suspend := true
	fields := strings.Fields(cmd)
	if len(fields) > 0 {
		if flag, ok := waitFlags[filepath.Base(fields[0])]; ok {
			suspend = false
			if !strings.Contains(cmd, flag) {
				cmd = fields[0] + " " + flag + strings.TrimPrefix(cmd, fields[0])
			}
		}
	}
	return config.Editor{Command: cmd, Suspend: &suspend}
}

// Suspends reports whether the editor takes over the terminal.
func Suspends(e config.Editor) bool { return e.Suspend == nil || *e.Suspend }

// Edit writes text to a temporary Markdown file, runs the editor on it and
// returns what the file holds afterwards. The file is left in place so a
// failed save does not lose the edit; the caller removes it.
func Edit(e config.Editor, text string) (edited, path string, err error) {
	f, err := os.CreateTemp("", "lazyocto-*.md")
	if err != nil {
		return "", "", err
	}
	path = f.Name()
	_, werr := f.WriteString(text)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		_ = os.Remove(path)
		return "", "", werr
	}

	command := e.Command
	if strings.Contains(command, "{file}") {
		command = strings.ReplaceAll(command, "{file}", shellQuote(path))
	} else {
		command += " " + shellQuote(path)
	}
	cmd := exec.Command("sh", "-c", command)
	var stderr bytes.Buffer
	if Suspends(e) {
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	} else {
		cmd.Stderr = &stderr
	}
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", path, fmt.Errorf("%s: %s", e.Command, msg)
	}

	b, err := os.ReadFile(path)
	if err != nil {
		return "", path, err
	}
	return string(b), path, nil
}
