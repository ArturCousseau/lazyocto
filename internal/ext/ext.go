// Package ext starts the external programs lazyocto hands work to: the web
// browser and diff pagers.
package ext

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"

	"github.com/ArturCousseau/lazyocto/internal/config"
)

// OpenURL opens url in the default browser without waiting for it.
func OpenURL(url string) error {
	name := "xdg-open"
	if runtime.GOOS == "darwin" {
		name = "open"
	}
	cmd := exec.Command(name, url)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// pagerCmd builds the shell command for a pager. The diff goes on stdin, or
// into a temporary file when the command has {file}; cleanup removes it.
func pagerCmd(p config.Pager, diff string) (cmd *exec.Cmd, cleanup func(), err error) {
	cleanup = func() {}
	command := p.Command
	var stdin *strings.Reader
	if strings.Contains(command, "{file}") {
		f, err := os.CreateTemp("", "lazyocto-*.patch")
		if err != nil {
			return nil, cleanup, err
		}
		cleanup = func() { _ = os.Remove(f.Name()) }
		_, werr := f.WriteString(diff)
		if cerr := f.Close(); werr == nil {
			werr = cerr
		}
		if werr != nil {
			cleanup()
			return nil, func() {}, werr
		}
		command = strings.ReplaceAll(command, "{file}", shellQuote(f.Name()))
	} else {
		stdin = strings.NewReader(diff)
	}

	cmd = exec.Command("sh", "-c", command)
	if stdin != nil {
		cmd.Stdin = stdin
	}
	return cmd, cleanup, nil
}

// RunInteractive hands the terminal to the pager and blocks until it exits.
// With {file} the pager keeps the terminal as stdin; otherwise stdin is the
// diff and the pager reads keys from /dev/tty, as less does.
func RunInteractive(p config.Pager, diff string) error {
	cmd, cleanup, err := pagerCmd(p, diff)
	defer cleanup()
	if err != nil {
		return err
	}
	if cmd.Stdin == nil {
		cmd.Stdin = os.Stdin
	}
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

// RunCapture runs a non-interactive pager and returns what it prints, ANSI
// colors included. width is passed as COLUMNS so tools like delta fit the
// pane.
func RunCapture(p config.Pager, diff string, width int) (string, error) {
	cmd, cleanup, err := pagerCmd(p, diff)
	defer cleanup()
	if err != nil {
		return "", err
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.Env = append(os.Environ(), "COLUMNS="+strconv.Itoa(width))
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("%s: %s", p.Command, msg)
	}
	return stdout.String(), nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
