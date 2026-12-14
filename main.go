// Command lazyocto is a lazygit-style terminal UI for GitHub pull requests
// and issues.
package main

import (
	"fmt"
	"os"

	"github.com/ArturCousseau/lazyocto/internal/gui"
)

func main() {
	if err := gui.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "lazyocto:", err)
		os.Exit(1)
	}
}
