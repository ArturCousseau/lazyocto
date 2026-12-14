package gh

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/ArturCousseau/lazyocto/internal/model"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseRepo(t *testing.T) {
	got, err := ParseRepo(fixture(t, "repo_view.json"))
	if err != nil {
		t.Fatal(err)
	}
	want := model.Repo{
		Owner:         "acme",
		Name:          "orchard",
		Description:   "A demo repository.",
		DefaultBranch: "main",
		Private:       true,
		Stars:         42,
		URL:           "https://github.com/acme/orchard",
	}
	if got != want {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

func TestParsePRs(t *testing.T) {
	prs, err := ParsePRs(fixture(t, "pr_list.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(prs) != 3 {
		t.Fatalf("got %d pull requests, want 3", len(prs))
	}

	open := prs[0]
	if open.Number != 12 || open.State != model.StateOpen || open.Author != "mira" ||
		open.HeadRef != "feat/reminders" || open.BaseRef != "main" ||
		open.ReviewDecision != "REVIEW_REQUIRED" ||
		open.Additions != 120 || open.Deletions != 7 || open.ChangedFiles != 4 {
		t.Errorf("open PR fields: %+v", open)
	}
	if !reflect.DeepEqual(open.Labels, []string{"enhancement"}) {
		t.Errorf("labels = %v", open.Labels)
	}
	if want := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC); !open.UpdatedAt.Equal(want) {
		t.Errorf("updatedAt = %v, want %v", open.UpdatedAt, want)
	}

	wantChecks := []model.Check{
		{Name: "build", Workflow: "CI", State: model.CheckPassed, Duration: 90 * time.Second,
			URL: "https://github.com/acme/orchard/actions/runs/1/job/1"},
		{Name: "test", Workflow: "CI", State: model.CheckPending,
			URL: "https://github.com/acme/orchard/actions/runs/1/job/2"},
		{Name: "ci/legacy", State: model.CheckPending, URL: "https://ci.example.com/42"},
	}
	if !reflect.DeepEqual(open.Checks, wantChecks) {
		t.Errorf("checks:\n got %+v\nwant %+v", open.Checks, wantChecks)
	}
	if open.ChecksState() != model.CheckPending {
		t.Errorf("open ChecksState = %v, want pending", open.ChecksState())
	}

	merged := prs[1]
	if merged.State != model.StateMerged || merged.Labels != nil {
		t.Errorf("merged PR: state %q labels %v", merged.State, merged.Labels)
	}
	wantStates := []model.CheckState{model.CheckFailed, model.CheckSkipped, model.CheckFailed}
	for i, c := range merged.Checks {
		if c.State != wantStates[i] {
			t.Errorf("merged check %d (%s) = %v, want %v", i, c.Name, c.State, wantStates[i])
		}
	}
	if merged.ChecksState() != model.CheckFailed {
		t.Errorf("merged ChecksState = %v, want failed", merged.ChecksState())
	}

	closed := prs[2]
	if closed.State != model.StateClosed || !closed.Draft || len(closed.Checks) != 0 {
		t.Errorf("closed PR: %+v", closed)
	}
	if closed.ChecksState() != model.CheckSkipped {
		t.Errorf("no checks should read as skipped, got %v", closed.ChecksState())
	}
}

func TestParseIssues(t *testing.T) {
	issues, err := ParseIssues(fixture(t, "issue_list.json"))
	if err != nil {
		t.Fatal(err)
	}
	want := []model.Issue{
		{Number: 8, Title: "Dark mode", State: model.StateOpen, URL: "https://github.com/acme/orchard/issues/8",
			Author: "kai", Labels: []string{"enhancement", "ui"}, Comments: 2,
			UpdatedAt: time.Date(2026, 12, 2, 8, 0, 0, 0, time.UTC), Body: "Please."},
		{Number: 7, Title: "Typo", State: model.StateClosed, URL: "https://github.com/acme/orchard/issues/7",
			Author: "lena", UpdatedAt: time.Date(2026, 11, 2, 8, 0, 0, 0, time.UTC)},
	}
	if !reflect.DeepEqual(issues, want) {
		t.Errorf("got  %+v\nwant %+v", issues, want)
	}
}

func TestParseErrors(t *testing.T) {
	bad := []byte(`{"not": "a list"`)
	if _, err := ParseRepo(bad); err == nil {
		t.Error("ParseRepo: want error")
	}
	if _, err := ParsePRs(bad); err == nil {
		t.Error("ParsePRs: want error")
	}
	if _, err := ParseIssues(bad); err == nil {
		t.Error("ParseIssues: want error")
	}
}

func TestParseEmptyLists(t *testing.T) {
	prs, err := ParsePRs([]byte("[]"))
	if err != nil || len(prs) != 0 {
		t.Errorf("ParsePRs([]) = %v, %v", prs, err)
	}
	issues, err := ParseIssues([]byte("[]"))
	if err != nil || len(issues) != 0 {
		t.Errorf("ParseIssues([]) = %v, %v", issues, err)
	}
}

func TestCheckRunState(t *testing.T) {
	cases := []struct {
		status, conclusion string
		want               model.CheckState
	}{
		{"COMPLETED", "SUCCESS", model.CheckPassed},
		{"COMPLETED", "FAILURE", model.CheckFailed},
		{"COMPLETED", "CANCELLED", model.CheckFailed},
		{"COMPLETED", "TIMED_OUT", model.CheckFailed},
		{"COMPLETED", "ACTION_REQUIRED", model.CheckFailed},
		{"COMPLETED", "SKIPPED", model.CheckSkipped},
		{"COMPLETED", "NEUTRAL", model.CheckSkipped},
		{"IN_PROGRESS", "", model.CheckPending},
		{"QUEUED", "", model.CheckPending},
		{"WAITING", "", model.CheckPending},
	}
	for _, c := range cases {
		if got := checkRunState(c.status, c.conclusion); got != c.want {
			t.Errorf("checkRunState(%q, %q) = %v, want %v", c.status, c.conclusion, got, c.want)
		}
	}
}

func TestParseBody(t *testing.T) {
	got, err := ParseBody([]byte(`{"body":"- [ ] a\r\n- [x] b"}`))
	if err != nil || got != "- [ ] a\r\n- [x] b" {
		t.Errorf("got %q, %v", got, err)
	}
	if got, err := ParseBody([]byte(`{"body":""}`)); err != nil || got != "" {
		t.Errorf("empty body: %q, %v", got, err)
	}
	if _, err := ParseBody([]byte(`{}`)); err == nil {
		t.Error("missing body field: want error")
	}
}

func TestDirtyFiles(t *testing.T) {
	status := " M internal/gui/gui.go\nM  README.md\n?? notes.txt\nR  old.go -> new.go\n D gone.go"
	want := []string{"internal/gui/gui.go", "README.md", "old.go -> new.go", "gone.go"}
	if got := dirtyFiles(status); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := dirtyFiles(""); got != nil {
		t.Errorf("clean tree: got %q", got)
	}
	if got := dirtyFiles("?? only-untracked.txt"); got != nil {
		t.Errorf("untracked only: got %q", got)
	}
}
