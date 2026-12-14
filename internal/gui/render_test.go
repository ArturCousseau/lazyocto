package gui

import (
	"regexp"
	"testing"
	"time"

	"github.com/ArturCousseau/lazyocto/internal/model"
)

var ansi = regexp.MustCompile("\x1b\\[[0-9;]*m")

func plain(s string) string { return ansi.ReplaceAllString(s, "") }

func TestVisibleLen(t *testing.T) {
	cases := map[string]int{
		"":                       0,
		"abc":                    3,
		green("ok"):              2,
		bold(cyan("#12")) + " x": 5,
		"ção":                    3,
	}
	for in, want := range cases {
		if got := visibleLen(in); got != want {
			t.Errorf("visibleLen(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestAgo(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{10 * time.Second, "now"},
		{5 * time.Minute, "5m"},
		{3 * time.Hour, "3h"},
		{50 * time.Hour, "2d"},
		{70 * 24 * time.Hour, "2mo"},
	}
	for _, c := range cases {
		if got := ago(time.Now().Add(-c.d)); got != c.want {
			t.Errorf("ago(-%v) = %q, want %q", c.d, got, c.want)
		}
	}
}

func TestMarkdown(t *testing.T) {
	in := "## Title\r\n- [x] done\r\n- [ ] todo\r\n- item\r\n```\r\ncode\r\n```\r\ntext"
	want := "Title\n  ✓ done\n  ○ todo\n  • item\n```\n  code\n```\ntext\n"
	if got := plain(markdown(in, -1)); got != want {
		t.Errorf("markdown:\n got %q\nwant %q", got, want)
	}
}

func TestColorDiff(t *testing.T) {
	in := "diff --git a/x b/x\n@@ -1 +1 @@\n-a\n+b\n ctx\n"
	got := colorDiff(in)
	if plain(got) != "diff --git a/x b/x\n@@ -1 +1 @@\n-a\n+b\n ctx" {
		t.Errorf("text changed: %q", plain(got))
	}
	for _, want := range []string{red("-a"), green("+b"), cyan("@@ -1 +1 @@"), bold("diff --git a/x b/x")} {
		if !regexp.MustCompile(regexp.QuoteMeta(want)).MatchString(got) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
}

func TestFilters(t *testing.T) {
	gui := &Gui{data: model.Data{
		PRs: []model.PullRequest{
			{Number: 3, State: model.StateOpen},
			{Number: 2, State: model.StateMerged},
			{Number: 1, State: model.StateClosed},
		},
		Issues: []model.Issue{
			{Number: 5, State: model.StateOpen},
			{Number: 4, State: model.StateClosed},
		},
	}}

	wantPRs := map[model.State][]int{
		model.StateOpen:   {3},
		model.StateMerged: {2},
		model.StateClosed: {1},
		"":                {3, 2, 1},
	}
	for i, f := range prFilters {
		gui.prFilter = i
		var got []int
		for _, pr := range gui.prs() {
			got = append(got, pr.Number)
		}
		if !equalInts(got, wantPRs[f]) {
			t.Errorf("PR filter %q: got %v, want %v", filterName(f), got, wantPRs[f])
		}
	}

	wantIssues := map[model.State][]int{
		model.StateOpen:   {5},
		model.StateClosed: {4},
		"":                {5, 4},
	}
	for i, f := range issueFilters {
		gui.issueFilter = i
		var got []int
		for _, is := range gui.issues() {
			got = append(got, is.Number)
		}
		if !equalInts(got, wantIssues[f]) {
			t.Errorf("issue filter %q: got %v, want %v", filterName(f), got, wantIssues[f])
		}
	}
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
