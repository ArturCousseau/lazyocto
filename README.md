# lazyocto

A terminal UI for GitHub pull requests and issues, in the style of
[lazygit](https://github.com/jesseduffield/lazygit): stacked panels on the
left, a detail pane on the right, keyboard and mouse.

> Work in progress. Not affiliated with GitHub or lazygit.

## Goals

- Browse pull requests, issues and checks of the current repository.
- Open diffs in [Hunk](https://www.hunk.dev/).
- Reuse the authentication of the [GitHub CLI](https://cli.github.com) (`gh`).
- Work the same on macOS and Linux.

## Usage

```sh
lazyocto                 # the repository of the current directory
lazyocto -R owner/name   # any repository gh can read
lazyocto -fake           # made-up data, no gh calls
```

Keys: `1`-`4` and `0` jump between panels, `tab`/`h`/`l` cycle them, `j`/`k`
select, `enter` on a pull request opens its diff in Hunk (or in the detail
pane when Hunk is missing), `o` opens the selection in the browser, `f`
filters pull requests and issues by state, `r` refreshes, `q` quits. Click focuses and selects; the wheel scrolls the panel under the
pointer.

## Requirements

- Go 1.27+ (to build)
- `gh`, logged in with `gh auth login`
- `hunk` (optional, for diffs)

## License

MIT
