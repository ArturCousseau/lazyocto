// Package model holds the domain types shown by the UI. They are filled
// either by the fake data set or by parsing `gh` output.
package model

import "time"

// Data is everything the UI shows for one repository.
type Data struct {
	Repo   Repo
	PRs    []PullRequest
	Issues []Issue
}

// State is the state of a pull request or issue as gh reports it.
type State string

const (
	StateOpen   State = "OPEN"
	StateClosed State = "CLOSED"
	StateMerged State = "MERGED" // pull requests only
)

// Kind tells pull requests and issues apart where both are handled the
// same way. The values are the gh subcommands.
type Kind string

const (
	KindPR    Kind = "pr"
	KindIssue Kind = "issue"
)

// Repo is the repository the UI is pointed at.
type Repo struct {
	Owner         string
	Name          string
	Description   string
	DefaultBranch string
	Private       bool
	Stars         int
	URL           string
}

// Local is the git clone lazyocto was started in.
type Local struct {
	Dir    string   // top level of the working tree
	Repo   string   // "owner/name" of the GitHub repository it belongs to
	Branch string   // current branch, or "HEAD" when detached
	Dirty  []string // tracked files with uncommitted changes
}

// FullName returns "owner/name".
func (r Repo) FullName() string { return r.Owner + "/" + r.Name }

// CheckState is the aggregated state of a check run.
type CheckState int

const (
	CheckPending CheckState = iota
	CheckPassed
	CheckFailed
	CheckSkipped
)

// Check is a single CI check run attached to a pull request.
type Check struct {
	Name     string
	Workflow string
	State    CheckState
	Duration time.Duration
	URL      string
}

// PullRequest is a pull request in any state.
type PullRequest struct {
	Number         int
	Title          string
	State          State
	URL            string
	Author         string
	HeadRef        string
	BaseRef        string
	Draft          bool
	ReviewDecision string // APPROVED, CHANGES_REQUESTED, REVIEW_REQUIRED or ""
	Labels         []string
	Additions      int
	Deletions      int
	ChangedFiles   int
	UpdatedAt      time.Time
	Body           string
	Checks         []Check
}

// ChecksState summarizes all checks of the pull request: failed wins over
// pending, pending wins over passed.
func (p PullRequest) ChecksState() CheckState {
	if len(p.Checks) == 0 {
		return CheckSkipped
	}
	state := CheckPassed
	for _, c := range p.Checks {
		switch c.State {
		case CheckFailed:
			return CheckFailed
		case CheckPending:
			state = CheckPending
		}
	}
	return state
}

// Issue is an issue in any state.
type Issue struct {
	Number    int
	Title     string
	State     State
	URL       string
	Author    string
	Labels    []string
	Comments  int
	UpdatedAt time.Time
	Body      string
}
