# lazyocto

A terminal UI for GitHub pull requests and issues, in the style of
[lazygit](https://github.com/jesseduffield/lazygit): stacked panels on the
left, a detail pane on the right, keyboard and mouse.

> Work in progress. Not affiliated with GitHub or lazygit.

## Goals

- Browse pull requests, issues and checks of the current repository.
- Open diffs in any pager: [Hunk](https://www.hunk.dev/), delta, less…
- Reuse the authentication of the [GitHub CLI](https://cli.github.com) (`gh`).
- Work the same on macOS and Linux.

## Install

```sh
go install github.com/ArturCousseau/lazyocto@latest
```

The binary lands in `$(go env GOBIN)`, or `$(go env GOPATH)/bin` (usually
`~/go/bin`) when `GOBIN` is unset; make sure that directory is in your
`PATH`. To install somewhere else, set `GOBIN`, for example
`GOBIN=~/.local/bin go install github.com/ArturCousseau/lazyocto@latest`.

From a clone: `go install .`

## Usage

```sh
lazyocto                 # the repository of the current directory
lazyocto -R owner/name   # any repository gh can read
lazyocto -fake           # made-up data, no gh calls
```

Keys: `1`-`4` and `0` jump between panels, `tab`/`h`/`l` cycle them, `j`/`k`
select, `enter` on a pull request shows its diff, `|` switches the diff
pager, `+` toggles full screen for the detail pane, `o` opens the selection in the browser, `f` filters pull requests
and issues by state, `r` refreshes, `q` quits.

In the detail pane of a pull request or issue, `]`/`[` select a checkbox of
its description and `space` toggles it; `e` opens the whole description in
your editor. lazyocto asks before writing, and refuses (then reloads) if the
description was edited on GitHub in the meantime. A refused edit stays in
its temporary file, whose path is shown. Click focuses and selects; the wheel scrolls the panel under the
pointer.

## Configuration

`~/.config/lazyocto/config.yml` (or `$XDG_CONFIG_HOME/lazyocto/config.yml`):

```yaml
diff:
  pagers:
    - command: hunk patch {file}     # takes over the terminal
      interactive: true
    - command: delta --paging=never  # output shows in the detail pane
    - command: less -R
      interactive: true
```

The diff goes to the pager on stdin, or as a temporary file when the command
contains `{file}`. Commands run through `sh`. Non-interactive pagers get
`COLUMNS` set to the width of the detail pane. `|` cycles through the pagers
and a built-in viewer. Without a config file lazyocto uses Hunk when it is
installed and the built-in viewer otherwise.

### Editor

Without an `editor` section, lazyocto uses the editor gh uses (`GH_EDITOR`,
`gh config get editor`, `VISUAL`, `EDITOR`, then `nano`). Zed, VS Code,
Cursor, Sublime Text and TextMate get their wait flag added and open in their
own window while lazyocto stays on screen; other editors take over the
terminal until you quit them. To choose:

```yaml
editor:
  command: code --wait {file}   # {file} is a temporary .md file
  suspend: false                # true for terminal editors (vim, micro, nano)
```

## Requirements

- Go 1.27+ (to build)
- `gh`, logged in with `gh auth login`
- A diff pager such as `hunk` or `delta` (optional)

## License

MIT
