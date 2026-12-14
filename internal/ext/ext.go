// Package ext starts the external programs lazyocto hands work to: the web
// browser and Hunk.
package ext

import (
	"os"
	"os/exec"
	"runtime"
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

// HasHunk reports whether the hunk binary is in PATH.
func HasHunk() bool {
	_, err := exec.LookPath("hunk")
	return err == nil
}

// Hunk shows a diff in `hunk patch`, attached to the terminal, and blocks
// until the user quits it. The diff goes through a temporary file so Hunk
// keeps the terminal as its stdin.
func Hunk(diff string) error {
	f, err := os.CreateTemp("", "lazyocto-*.patch")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString(diff); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}

	cmd := exec.Command("hunk", "patch", f.Name())
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
