# lazyocto

A lazygit-style TUI for GitHub pull requests and issues. Go, built on
`github.com/jesseduffield/gocui`.

## Rules

- Everything in the repository is written in English: code, identifiers,
  comments, commit messages, PR and issue text, README and docs.
- Conventional Commits (`feat:`, `fix:`, `docs:`, `chore:`, `refactor:`, `test:`, `ci:`).
- Data comes from the `gh` CLI (`gh ... --json`, `gh api`); never store tokens.
- Start read-only. Actions that change a repository (merge, checkout, review)
  come later and must be explicit.
- The repository is private until there is a working version and a README.
