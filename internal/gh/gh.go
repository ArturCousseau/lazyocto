// Package gh reads repository data through the GitHub CLI. It never sees a
// token: authentication is whatever `gh auth login` set up.
package gh

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"

	"github.com/ArturCousseau/lazyocto/internal/model"
)

// Limit is how many pull requests and issues are fetched per list.
const Limit = 100

const prFields = "number,title,state,url,author,headRefName,baseRefName,isDraft,reviewDecision," +
	"labels,additions,deletions,changedFiles,updatedAt,body,statusCheckRollup"

const issueFields = "number,title,state,url,author,labels,comments,updatedAt,body"

const repoFields = "owner,name,description,defaultBranchRef,isPrivate,stargazerCount,url"

// Client runs `gh`. Repo is "owner/name"; empty means the repository of the
// current directory, as gh itself decides.
type Client struct {
	Repo string
}

// repoArgs adds the repository selector to a pr or issue command.
func (c Client) repoArgs(args ...string) []string {
	if c.Repo != "" {
		args = append(args, "--repo", c.Repo)
	}
	return args
}

func (c Client) run(ctx context.Context, args ...string) ([]byte, error) {
	return c.runInput(ctx, nil, args...)
}

func (c Client) runInput(ctx context.Context, stdin io.Reader, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "gh", args...)
	cmd.Stdin = stdin
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, errors.New("gh not found in PATH; install it from https://cli.github.com")
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("gh %s: %s", args[0]+" "+args[1], msg)
	}
	return stdout.Bytes(), nil
}

// Load fetches the repository, its pull requests and its issues. The three
// gh calls run in parallel.
func (c Client) Load(ctx context.Context) (model.Data, error) {
	var (
		data model.Data
		wg   sync.WaitGroup
		errs [3]error
	)
	limit := strconv.Itoa(Limit)

	repoArgs := []string{"repo", "view", "--json", repoFields}
	if c.Repo != "" {
		repoArgs = append(repoArgs, c.Repo) // repo view takes it as an argument, not --repo
	}

	wg.Go(func() {
		out, err := c.run(ctx, repoArgs...)
		if err == nil {
			data.Repo, err = ParseRepo(out)
		}
		errs[0] = err
	})
	wg.Go(func() {
		out, err := c.run(ctx, c.repoArgs("pr", "list", "--state", "all", "--limit", limit, "--json", prFields)...)
		if err == nil {
			data.PRs, err = ParsePRs(out)
		}
		errs[1] = err
	})
	wg.Go(func() {
		out, err := c.run(ctx, c.repoArgs("issue", "list", "--state", "all", "--limit", limit, "--json", issueFields)...)
		if err == nil {
			data.Issues, err = ParseIssues(out)
		}
		errs[2] = err
	})
	wg.Wait()

	// The repo error comes first: when it fails, the others fail the same way.
	return data, firstNonNil(errs[:])
}

func firstNonNil(errs []error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// Diff returns the unified diff of a pull request.
func (c Client) Diff(ctx context.Context, number int) (string, error) {
	out, err := c.run(ctx, c.repoArgs("pr", "diff", strconv.Itoa(number), "--color", "never")...)
	return string(out), err
}

// Body returns the current body of a pull request or issue, read fresh
// from GitHub.
func (c Client) Body(ctx context.Context, kind model.Kind, number int) (string, error) {
	out, err := c.run(ctx, c.repoArgs(string(kind), "view", strconv.Itoa(number), "--json", "body")...)
	if err != nil {
		return "", err
	}
	return ParseBody(out)
}

// SetBody replaces the body of a pull request or issue.
func (c Client) SetBody(ctx context.Context, kind model.Kind, number int, body string) error {
	_, err := c.runInput(ctx, strings.NewReader(body),
		c.repoArgs(string(kind), "edit", strconv.Itoa(number), "--body-file", "-")...)
	return err
}

// Local describes the git clone in the current directory. It ignores
// Client.Repo: the point is to find out which repository is on disk.
func (c Client) Local(ctx context.Context) (model.Local, error) {
	var loc model.Local
	top, err := git(ctx, "", "rev-parse", "--show-toplevel")
	if err != nil {
		return loc, errors.New("not inside a git repository")
	}
	loc.Dir = top
	if loc.Branch, err = git(ctx, top, "rev-parse", "--abbrev-ref", "HEAD"); err != nil {
		return loc, err
	}
	status, err := git(ctx, top, "status", "--porcelain")
	if err != nil {
		return loc, err
	}
	loc.Dirty = dirtyFiles(status)

	out, err := Client{}.run(ctx, "repo", "view", "--json", "nameWithOwner", "--jq", ".nameWithOwner")
	if err != nil {
		return loc, err
	}
	loc.Repo = strings.TrimSpace(string(out))
	return loc, nil
}

// dirtyFiles lists the tracked files in `git status --porcelain` output.
// Untracked files ("??") do not block a checkout, so they are left out.
func dirtyFiles(status string) []string {
	var out []string
	for _, line := range strings.Split(status, "\n") {
		if len(line) < 4 || strings.HasPrefix(line, "??") {
			continue
		}
		out = append(out, line[3:])
	}
	return out
}

// Checkout runs gh pr checkout in the current directory.
func (c Client) Checkout(ctx context.Context, number int) error {
	_, err := c.run(ctx, c.repoArgs("pr", "checkout", strconv.Itoa(number))...)
	return err
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", args[0], msg)
	}
	return strings.TrimRight(stdout.String(), "\n"), nil
}
