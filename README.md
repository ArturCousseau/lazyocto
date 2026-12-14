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

## Requirements

- Go 1.27+ (to build)
- `gh`, logged in with `gh auth login`
- `hunk` (optional, for diffs)

## License

MIT
