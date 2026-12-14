// Command lazyocto is a lazygit-style terminal UI for GitHub pull requests
// and issues.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/ArturCousseau/lazyocto/internal/fake"
	"github.com/ArturCousseau/lazyocto/internal/gh"
	"github.com/ArturCousseau/lazyocto/internal/gui"
	"github.com/ArturCousseau/lazyocto/internal/model"
)

func main() {
	repo := flag.String("R", "", "repository as `owner/name` (default: the repository of the current directory)")
	useFake := flag.Bool("fake", false, "show made-up data instead of calling gh")
	flag.Parse()

	opts := gui.Options{Load: gh.Client{Repo: *repo}.Load}
	if *useFake {
		opts = gui.Options{
			Load:  func(context.Context) (model.Data, error) { return fake.Load(), nil },
			Label: "fake data",
		}
	}

	if err := gui.Run(opts); err != nil {
		fmt.Fprintln(os.Stderr, "lazyocto:", err)
		os.Exit(1)
	}
}
