// Package fake provides a made-up data set so the layout can be reviewed
// without calling `gh`.
package fake

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/ArturCousseau/lazyocto/internal/model"
)

func ago(d time.Duration) time.Time { return time.Now().Add(-d) }

const (
	hour = time.Hour
	day  = 24 * time.Hour
)

func checks(states ...model.CheckState) []model.Check {
	names := []struct{ workflow, name string }{
		{"CI", "build"},
		{"CI", "test (ubuntu-latest)"},
		{"CI", "test (macos-latest)"},
		{"CI", "lint"},
		{"Release", "goreleaser check"},
	}
	out := make([]model.Check, len(states))
	for i, s := range states {
		n := names[i%len(names)]
		out[i] = model.Check{
			Name:     n.name,
			Workflow: n.workflow,
			State:    s,
			Duration: time.Duration(40+i*23) * time.Second,
		}
	}
	return out
}

// Load returns the fake data set.
func Load() model.Data {
	const (
		ok   = model.CheckPassed
		fail = model.CheckFailed
		wait = model.CheckPending
		skip = model.CheckSkipped
	)
	d := model.Data{
		Repo: model.Repo{
			Owner:         "acme",
			Name:          "orchard",
			Description:   "A small task tracker for gardeners. Fake repository used for demos.",
			DefaultBranch: "main",
			Private:       false,
			Stars:         128,
		},
		PRs: []model.PullRequest{
			{
				Number: 87, Title: "feat: add watering schedule reminders", Author: "mira",
				HeadRef: "feat/watering-reminders", BaseRef: "main",
				ReviewDecision: "REVIEW_REQUIRED", Labels: []string{"enhancement"},
				Additions: 412, Deletions: 37, ChangedFiles: 14, UpdatedAt: ago(2 * hour),
				Body:   "## Summary\n\nAdds a reminder job that sends a notification when a bed has not been watered for the configured interval.\n\n## Changes\n\n- New `scheduler` package with a cron-like ticker\n- `beds.last_watered_at` column and migration\n- Settings page toggle\n\n## Testing\n\n```\ngo test ./scheduler/...\n```\n\nCloses #80.",
				Checks: checks(ok, ok, wait, ok),
			},
			{
				Number: 86, Title: "fix: crash when a plot has no beds", Author: "tomasz",
				HeadRef: "fix/empty-plot", BaseRef: "main",
				ReviewDecision: "APPROVED", Labels: []string{"bug"},
				Additions: 18, Deletions: 4, ChangedFiles: 2, UpdatedAt: ago(5 * hour),
				Body:   "Guards the summary view against an empty slice.\n\nFixes #84.",
				Checks: checks(ok, ok, ok, ok),
			},
			{
				Number: 85, Title: "chore(deps): bump golang.org/x/text to 0.32.0", Author: "dependabot",
				HeadRef: "dependabot/go_modules/golang.org/x/text-0.32.0", BaseRef: "main",
				Labels:    []string{"dependencies"},
				Additions: 3, Deletions: 3, ChangedFiles: 2, UpdatedAt: ago(1 * day),
				Body:   "Bumps golang.org/x/text from 0.31.0 to 0.32.0.",
				Checks: checks(ok, fail, ok, ok),
			},
			{
				Number: 83, Title: "refactor: split storage layer into interfaces", Author: "mira",
				HeadRef: "refactor/storage", BaseRef: "main", Draft: true,
				Additions: 960, Deletions: 702, ChangedFiles: 31, UpdatedAt: ago(2 * day),
				Body:   "Draft. Moves SQL access behind `Store` so tests can use an in-memory fake.\n\n- [x] beds\n- [x] plots\n- [ ] harvests\n- [ ] users",
				Checks: checks(wait, wait, wait, skip),
			},
			{
				Number: 81, Title: "docs: explain self-hosting with Docker", Author: "ana-p",
				HeadRef: "docs/docker", BaseRef: "main",
				ReviewDecision: "CHANGES_REQUESTED", Labels: []string{"documentation"},
				Additions: 120, Deletions: 8, ChangedFiles: 3, UpdatedAt: ago(3 * day),
				Body:   "Adds a `docs/self-hosting.md` page and a sample `compose.yaml`.",
				Checks: checks(ok, ok),
			},
			{
				Number: 79, Title: "feat: export harvest log as CSV", Author: "jules",
				HeadRef: "feat/csv-export", BaseRef: "main",
				ReviewDecision: "REVIEW_REQUIRED", Labels: []string{"enhancement", "good first issue"},
				Additions: 156, Deletions: 12, ChangedFiles: 5, UpdatedAt: ago(4 * day),
				Body:   "Adds an **Export** button to the harvest page.",
				Checks: checks(ok, ok, ok, fail, ok),
			},
			{
				Number: 76, Title: "ci: cache Go modules between jobs", Author: "tomasz",
				HeadRef: "ci/cache", BaseRef: "main",
				ReviewDecision: "APPROVED", Labels: []string{"ci"},
				Additions: 14, Deletions: 2, ChangedFiles: 1, UpdatedAt: ago(6 * day),
				Body:   "Cuts CI time from ~4m to ~1m30s.",
				Checks: checks(ok, ok, ok),
			},
			{
				Number: 72, Title: "feat: frost warnings from weather API", Author: "ana-p",
				HeadRef: "feat/frost", BaseRef: "main", Draft: true,
				Labels:    []string{"enhancement", "needs design"},
				Additions: 288, Deletions: 19, ChangedFiles: 9, UpdatedAt: ago(11 * day),
				Body: "Early draft, API choice still open.",
			},
			{
				Number: 70, Title: "fix: timezone of planting dates", Author: "jules",
				HeadRef: "fix/tz", BaseRef: "main",
				ReviewDecision: "REVIEW_REQUIRED", Labels: []string{"bug"},
				Additions: 42, Deletions: 30, ChangedFiles: 4, UpdatedAt: ago(15 * day),
				Body:   "Dates were stored in local time and read back as UTC.",
				Checks: checks(fail, fail, ok, ok),
			},
		},
		Issues: []model.Issue{
			{Number: 88, Title: "Dark mode for the calendar view", Author: "kai", Labels: []string{"enhancement"}, Comments: 2, UpdatedAt: ago(1 * hour),
				Body: "The calendar is very bright at night. A dark theme that follows the OS setting would be great."},
			{Number: 84, Title: "Crash when opening a plot with no beds", Author: "lena", Labels: []string{"bug"}, Comments: 5, UpdatedAt: ago(6 * hour),
				Body: "## Steps\n\n1. Create a plot\n2. Open it before adding beds\n\n## Result\n\n```\npanic: runtime error: index out of range [0] with length 0\n```"},
			{Number: 82, Title: "Support metric and imperial units", Author: "kai", Labels: []string{"enhancement", "i18n"}, Comments: 7, UpdatedAt: ago(1 * day),
				Body: "Spacing is shown in cm only."},
			{Number: 80, Title: "Reminders when a bed needs watering", Author: "mira", Labels: []string{"enhancement"}, Comments: 3, UpdatedAt: ago(2 * day),
				Body: "Being worked on in #87.\n\n- [x] Store last watering time\n- [ ] Scheduler\n- [ ] Notification settings\n- [ ] Docs"},
			{Number: 78, Title: "Docs: how to back up the database", Author: "ana-p", Labels: []string{"documentation"}, Comments: 0, UpdatedAt: ago(3 * day),
				Body: "Self-hosters ask this a lot."},
			{Number: 75, Title: "Seed catalog search is case sensitive", Author: "lena", Labels: []string{"bug", "good first issue"}, Comments: 1, UpdatedAt: ago(5 * day),
				Body: "Searching `tomato` does not find `Tomato`."},
			{Number: 74, Title: "Import plantings from a spreadsheet", Author: "jules", Labels: []string{"enhancement"}, Comments: 4, UpdatedAt: ago(8 * day),
				Body: "CSV first, maybe XLSX later."},
			{Number: 71, Title: "Slow startup with 10k harvest entries", Author: "tomasz", Labels: []string{"performance"}, Comments: 6, UpdatedAt: ago(9 * day),
				Body: "Startup takes ~8s. Profiling points at the summary query."},
			{Number: 68, Title: "Companion planting hints", Author: "kai", Labels: []string{"enhancement", "needs design"}, Comments: 9, UpdatedAt: ago(12 * day),
				Body: "Show which plants grow well next to each other."},
			{Number: 66, Title: "Typo on the settings page", Author: "lena", Labels: []string{"good first issue"}, Comments: 0, UpdatedAt: ago(14 * day),
				Body: "\"Notifcations\" should be \"Notifications\"."},
			{Number: 61, Title: "Mobile layout breaks under 360px", Author: "ana-p", Labels: []string{"bug", "ui"}, Comments: 2, UpdatedAt: ago(20 * day),
				Body: "The sidebar overlaps the content."},
			{Number: 57, Title: "Publish a container image", Author: "tomasz", Labels: []string{"ci"}, Comments: 3, UpdatedAt: ago(31 * day),
				Body: "GHCR would be enough."},
		},
	}

	// Everything starts open; a few are merged or closed so the state
	// filter has something to show.
	for i := range d.PRs {
		d.PRs[i].State = model.StateOpen
		d.PRs[i].URL = "https://github.com/acme/orchard/pull/" + strconv.Itoa(d.PRs[i].Number)
	}
	for i := range d.Issues {
		d.Issues[i].State = model.StateOpen
		d.Issues[i].URL = "https://github.com/acme/orchard/issues/" + strconv.Itoa(d.Issues[i].Number)
	}
	d.PRs[6].State = model.StateMerged     // #76
	d.PRs[7].State = model.StateClosed     // #72
	d.Issues[9].State = model.StateClosed  // #66
	d.Issues[11].State = model.StateClosed // #57
	return d
}

// Diff returns a small made-up diff for any pull request.
func Diff(context.Context, int) (string, error) {
	return `diff --git a/scheduler/reminder.go b/scheduler/reminder.go
index 3b18e51..a9c2f04 100644
--- a/scheduler/reminder.go
+++ b/scheduler/reminder.go
@@ -12,9 +12,14 @@ type Reminder struct {
 	Bed      string
-	Interval time.Duration
+	Interval time.Duration // how long a bed may go unwatered
+	Quiet    bool          // no notifications at night
 }
 
 func (r Reminder) Due(lastWatered time.Time) bool {
-	return time.Since(lastWatered) > r.Interval
+	if r.Interval <= 0 {
+		return false
+	}
+	return time.Since(lastWatered) > r.Interval
 }
`, nil
}

// Remote is an in-memory stand-in for GitHub: it serves the fake data set
// and keeps body edits, so write actions can be tried without gh.
type Remote struct {
	mu   sync.Mutex
	data model.Data

	// local plays the clone lazyocto runs in; Checkout moves it to
	// the pull request's branch.
	local model.Local
}

// NewRemote returns a Remote holding a fresh fake data set.
func NewRemote() *Remote {
	return &Remote{
		data:  Load(),
		local: model.Local{Dir: "/home/demo/orchard", Repo: "acme/orchard", Branch: "main"},
	}
}

// Local returns the fake clone.
func (r *Remote) Local(context.Context) (model.Local, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	loc := r.local
	loc.Dirty = slices.Clone(loc.Dirty)
	return loc, nil
}

// Checkout switches the fake clone to the head branch of a pull request.
func (r *Remote) Checkout(_ context.Context, number int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, pr := range r.data.PRs {
		if pr.Number == number {
			r.local.Branch = pr.HeadRef
			return nil
		}
	}
	return fmt.Errorf("pull request #%d not found", number)
}

// SetLocal replaces the fake clone, for tests.
func (r *Remote) SetLocal(loc model.Local) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.local = loc
}

// Load returns a copy of the current data.
func (r *Remote) Load(context.Context) (model.Data, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	d := r.data
	d.PRs = slices.Clone(d.PRs)
	d.Issues = slices.Clone(d.Issues)
	return d, nil
}

// Body returns the current body of a pull request or issue.
func (r *Remote) Body(_ context.Context, kind model.Kind, number int) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p := r.body(kind, number); p != nil {
		return *p, nil
	}
	return "", fmt.Errorf("%s #%d not found", kind, number)
}

// SetBody replaces the body of a pull request or issue.
func (r *Remote) SetBody(_ context.Context, kind model.Kind, number int, body string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.body(kind, number)
	if p == nil {
		return fmt.Errorf("%s #%d not found", kind, number)
	}
	*p = body
	return nil
}

func (r *Remote) body(kind model.Kind, number int) *string {
	switch kind {
	case model.KindPR:
		for i := range r.data.PRs {
			if r.data.PRs[i].Number == number {
				return &r.data.PRs[i].Body
			}
		}
	case model.KindIssue:
		for i := range r.data.Issues {
			if r.data.Issues[i].Number == number {
				return &r.data.Issues[i].Body
			}
		}
	}
	return nil
}
