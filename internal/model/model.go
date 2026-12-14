// Package model holds the domain types shown by the UI. They are filled
// either by the fake data set or, later, by parsing `gh` output.
package model

import "time"

// Repo is the repository the UI is pointed at.
type Repo struct {
	Owner         string
	Name          string
	Description   string
	DefaultBranch string
	Private       bool
	Stars         int
	OpenPRs       int
	OpenIssues    int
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
}

// PullRequest is an open (or draft) pull request.
type PullRequest struct {
	Number         int
	Title          string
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

// Issue is an open issue.
type Issue struct {
	Number    int
	Title     string
	Author    string
	Labels    []string
	Comments  int
	UpdatedAt time.Time
	Body      string
}
