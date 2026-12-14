// Command lazyocto is a lazygit-style terminal UI for GitHub pull requests
// and issues.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/ArturCousseau/lazyocto/internal/config"
	"github.com/ArturCousseau/lazyocto/internal/fake"
	"github.com/ArturCousseau/lazyocto/internal/gh"
	"github.com/ArturCousseau/lazyocto/internal/gui"
	"github.com/ArturCousseau/lazyocto/internal/model"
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

	client := gh.Client{Repo: *repo}
	opts := gui.Options{Load: client.Load, Diff: client.Diff, Pagers: cfg.Diff.Pagers}
	if *useFake {
		opts.Load = func(context.Context) (model.Data, error) { return fake.Load(), nil }
		opts.Diff = fake.Diff
		opts.Label = "fake data"
	}

	if err := gui.Run(opts); err != nil {
		fmt.Fprintln(os.Stderr, "lazyocto:", err)
		os.Exit(1)
	}
}
