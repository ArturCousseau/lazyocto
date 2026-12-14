package tasks

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	body := "## Plan\r\n" +
		"- [x] beds\r\n" +
		"- [ ] plots\r\n" +
		"  * [X] nested\r\n" +
		"1. [ ] numbered\r\n" +
		"- [] not a task\r\n" +
		"- [ ]no space after box\r\n" +
		"text - [ ] not at line start\r\n" +
		"```\r\n" +
		"- [ ] inside code\r\n" +
		"```\r\n" +
		"+ [ ]"
	want := []Task{
		{Line: 1, Done: true, Text: "beds"},
		{Line: 2, Done: false, Text: "plots"},
		{Line: 3, Done: true, Text: "nested"},
		{Line: 4, Done: false, Text: "numbered"},
		{Line: 11, Done: false, Text: ""},
	}
	if got := Parse(body); !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestParseFences(t *testing.T) {
	body := "~~~~\n- [ ] in tilde block\n```\n- [ ] still inside\n~~~~\n- [ ] after"
	got := Parse(body)
	if len(got) != 1 || got[0].Line != 5 {
		t.Errorf("got %+v, want only line 5", got)
	}
}

func TestToggle(t *testing.T) {
	body := "intro\r\n- [ ] one\r\n- [x] two\r\n  - [X] three"
	cases := []struct {
		line int
		want string
	}{
		{1, "intro\r\n- [x] one\r\n- [x] two\r\n  - [X] three"},
		{2, "intro\r\n- [ ] one\r\n- [ ] two\r\n  - [X] three"},
		{3, "intro\r\n- [ ] one\r\n- [x] two\r\n  - [ ] three"},
	}
	for _, c := range cases {
		got, err := Toggle(body, c.line)
		if err != nil {
			t.Fatalf("line %d: %v", c.line, err)
		}
		if got != c.want {
			t.Errorf("line %d:\n got %q\nwant %q", c.line, got, c.want)
		}
	}
}

func TestToggleTwiceRestores(t *testing.T) {
	body := "- [ ] a\n- [x] b\n"
	for _, task := range Parse(body) {
		once, err := Toggle(body, task.Line)
		if err != nil {
			t.Fatal(err)
		}
		twice, err := Toggle(once, task.Line)
		if err != nil {
			t.Fatal(err)
		}
		if twice != body {
			t.Errorf("line %d: %q, want %q", task.Line, twice, body)
		}
	}
}

func TestToggleRejects(t *testing.T) {
	body := "text\n```\n- [ ] code\n```"
	for _, line := range []int{-1, 0, 2, 9} {
		if _, err := Toggle(body, line); err == nil {
			t.Errorf("line %d: want error", line)
		}
	}
}
