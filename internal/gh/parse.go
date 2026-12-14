package gh

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/ArturCousseau/lazyocto/internal/model"
)

// JSON shapes of `gh ... --json`. Only the fields lazyocto reads.

type login struct {
	Login string `json:"login"`
}

type label struct {
	Name string `json:"name"`
}

type repoJSON struct {
	Owner            login  `json:"owner"`
	Name             string `json:"name"`
	Description      string `json:"description"`
	DefaultBranchRef struct {
		Name string `json:"name"`
	} `json:"defaultBranchRef"`
	IsPrivate      bool   `json:"isPrivate"`
	StargazerCount int    `json:"stargazerCount"`
	URL            string `json:"url"`
}

// checkJSON covers both kinds of entries in statusCheckRollup: CheckRun
// (GitHub Actions and apps) and StatusContext (the older commit status API).
type checkJSON struct {
	Typename     string    `json:"__typename"`
	Name         string    `json:"name"`
	WorkflowName string    `json:"workflowName"`
	Status       string    `json:"status"`
	Conclusion   string    `json:"conclusion"`
	DetailsURL   string    `json:"detailsUrl"`
	StartedAt    time.Time `json:"startedAt"`
	CompletedAt  time.Time `json:"completedAt"`

	// StatusContext only.
	Context   string `json:"context"`
	State     string `json:"state"`
	TargetURL string `json:"targetUrl"`
}

type prJSON struct {
	Number            int         `json:"number"`
	Title             string      `json:"title"`
	State             string      `json:"state"`
	URL               string      `json:"url"`
	Author            login       `json:"author"`
	HeadRefName       string      `json:"headRefName"`
	BaseRefName       string      `json:"baseRefName"`
	IsDraft           bool        `json:"isDraft"`
	ReviewDecision    string      `json:"reviewDecision"`
	Labels            []label     `json:"labels"`
	Additions         int         `json:"additions"`
	Deletions         int         `json:"deletions"`
	ChangedFiles      int         `json:"changedFiles"`
	UpdatedAt         time.Time   `json:"updatedAt"`
	Body              string      `json:"body"`
	StatusCheckRollup []checkJSON `json:"statusCheckRollup"`
}

type issueJSON struct {
	Number    int               `json:"number"`
	Title     string            `json:"title"`
	State     string            `json:"state"`
	URL       string            `json:"url"`
	Author    login             `json:"author"`
	Labels    []label           `json:"labels"`
	Comments  []json.RawMessage `json:"comments"`
	UpdatedAt time.Time         `json:"updatedAt"`
	Body      string            `json:"body"`
}

// ParseRepo parses `gh repo view --json`.
func ParseRepo(b []byte) (model.Repo, error) {
	var r repoJSON
	if err := json.Unmarshal(b, &r); err != nil {
		return model.Repo{}, fmt.Errorf("parse repo: %w", err)
	}
	return model.Repo{
		Owner:         r.Owner.Login,
		Name:          r.Name,
		Description:   r.Description,
		DefaultBranch: r.DefaultBranchRef.Name,
		Private:       r.IsPrivate,
		Stars:         r.StargazerCount,
		URL:           r.URL,
	}, nil
}

// ParseBody parses `gh pr view --json body` (or issue view).
func ParseBody(b []byte) (string, error) {
	var v struct {
		Body *string `json:"body"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return "", fmt.Errorf("parse body: %w", err)
	}
	if v.Body == nil {
		return "", errors.New("parse body: no body field")
	}
	return *v.Body, nil
}

// ParsePRs parses `gh pr list --json`.
func ParsePRs(b []byte) ([]model.PullRequest, error) {
	var in []prJSON
	if err := json.Unmarshal(b, &in); err != nil {
		return nil, fmt.Errorf("parse pull requests: %w", err)
	}
	out := make([]model.PullRequest, len(in))
	for i, p := range in {
		checks := make([]model.Check, len(p.StatusCheckRollup))
		for j, c := range p.StatusCheckRollup {
			checks[j] = parseCheck(c)
		}
		out[i] = model.PullRequest{
			Number:         p.Number,
			Title:          p.Title,
			State:          model.State(p.State),
			URL:            p.URL,
			Author:         p.Author.Login,
			HeadRef:        p.HeadRefName,
			BaseRef:        p.BaseRefName,
			Draft:          p.IsDraft,
			ReviewDecision: p.ReviewDecision,
			Labels:         labelNames(p.Labels),
			Additions:      p.Additions,
			Deletions:      p.Deletions,
			ChangedFiles:   p.ChangedFiles,
			UpdatedAt:      p.UpdatedAt,
			Body:           p.Body,
			Checks:         checks,
		}
	}
	return out, nil
}

// ParseIssues parses `gh issue list --json`.
func ParseIssues(b []byte) ([]model.Issue, error) {
	var in []issueJSON
	if err := json.Unmarshal(b, &in); err != nil {
		return nil, fmt.Errorf("parse issues: %w", err)
	}
	out := make([]model.Issue, len(in))
	for i, is := range in {
		out[i] = model.Issue{
			Number:    is.Number,
			Title:     is.Title,
			State:     model.State(is.State),
			URL:       is.URL,
			Author:    is.Author.Login,
			Labels:    labelNames(is.Labels),
			Comments:  len(is.Comments),
			UpdatedAt: is.UpdatedAt,
			Body:      is.Body,
		}
	}
	return out, nil
}

func labelNames(ls []label) []string {
	if len(ls) == 0 {
		return nil
	}
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = l.Name
	}
	return out
}

func parseCheck(c checkJSON) model.Check {
	out := model.Check{
		Name:     c.Name,
		Workflow: c.WorkflowName,
		URL:      c.DetailsURL,
	}
	if c.Typename == "StatusContext" {
		out.Name = c.Context
		out.URL = c.TargetURL
		out.State = statusState(c.State)
	} else {
		out.State = checkRunState(c.Status, c.Conclusion)
	}
	if !c.StartedAt.IsZero() && !c.CompletedAt.IsZero() {
		out.Duration = c.CompletedAt.Sub(c.StartedAt)
	}
	return out
}

func checkRunState(status, conclusion string) model.CheckState {
	if status != "COMPLETED" {
		return model.CheckPending
	}
	switch conclusion {
	case "SUCCESS":
		return model.CheckPassed
	case "SKIPPED", "NEUTRAL":
		return model.CheckSkipped
	default: // FAILURE, CANCELLED, TIMED_OUT, ACTION_REQUIRED, STARTUP_FAILURE, STALE
		return model.CheckFailed
	}
}

func statusState(state string) model.CheckState {
	switch state {
	case "SUCCESS":
		return model.CheckPassed
	case "PENDING", "EXPECTED":
		return model.CheckPending
	default: // FAILURE, ERROR
		return model.CheckFailed
	}
}
