// Command lazyocto is a lazygit-style terminal UI for GitHub pull requests
// and issues.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/ArturCousseau/lazyocto/internal/config"
	"github.com/ArturCousseau/lazyocto/internal/ext"
	"github.com/ArturCousseau/lazyocto/internal/fake"
	"github.com/ArturCousseau/lazyocto/internal/gh"
	"github.com/ArturCousseau/lazyocto/internal/gui"
)

func main() {
	repo := flag.String("R", "", "repository as `owner/name` (default: the repository of the current directory)")
	useFake := flag.Bool("fake", false, "show made-up data instead of calling gh")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "lazyocto: config:", err)
		os.Exit(1)
	}

	// No editor command configured: use gh's editor, keeping a configured
	// suspend setting.
	editor := cfg.Editor
	if editor.Command == "" {
		def := ext.DefaultEditor()
		if editor.Suspend != nil {
			def.Suspend = editor.Suspend
		}
		editor = def
	}

	client := gh.Client{Repo: *repo}
	opts := gui.Options{
		Load:     client.Load,
		Diff:     client.Diff,
		Body:     client.Body,
		SetBody:  client.SetBody,
		Local:    client.Local,
		Checkout: client.Checkout,
		Editor:   editor,
		Pagers:   cfg.Diff.Pagers,
	}
	if *useFake {
		remote := fake.NewRemote()
		opts.Load, opts.Diff = remote.Load, fake.Diff
		opts.Body, opts.SetBody = remote.Body, remote.SetBody
		opts.Local, opts.Checkout = remote.Local, remote.Checkout
		opts.Label = "fake data"
	}

	if err := gui.Run(opts); err != nil {
		fmt.Fprintln(os.Stderr, "lazyocto:", err)
		os.Exit(1)
	}
}
