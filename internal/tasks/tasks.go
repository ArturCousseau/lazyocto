// Package tasks finds and toggles Markdown task list items ("- [ ] x") in
// pull request and issue bodies, the same items GitHub renders as
// checkboxes.
package tasks

import (
	"fmt"
	"regexp"
	"strings"
)

// Task is one checkbox of a body.
type Task struct {
	Line int // index of the line in the body, split on "\n"
	Done bool
	Text string
}

// item matches a list marker followed by a checkbox: "- [ ] ", "* [x] ",
// "1. [X] ". Group 1 ends right before the box character.
var item = regexp.MustCompile(`^(\s*(?:[-*+]|\d+[.)])\s+\[)([ xX])\](?:\s+|$)`)

// Parse returns the tasks of a body, skipping fenced code blocks.
func Parse(body string) []Task {
	var out []Task
	fence := ""
	for i, line := range strings.Split(body, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if f := fenceOf(line); f != "" {
			switch {
			case fence == "":
				fence = f
			case strings.HasPrefix(f, fence):
				fence = ""
			}
			continue
		}
		if fence != "" {
			continue
		}
		m := item.FindStringSubmatchIndex(line)
		if m == nil {
			continue
		}
		out = append(out, Task{
			Line: i,
			Done: line[m[4]] != ' ',
			Text: strings.TrimSpace(line[m[1]:]),
		})
	}
	return out
}

// fenceOf returns the fence ("```" or "~~~", possibly longer) that opens
// or closes a code block on this line, or "".
func fenceOf(line string) string {
	t := strings.TrimLeft(line, " ")
	if len(line)-len(t) > 3 {
		return ""
	}
	for _, c := range []string{"`", "~"} {
		n := len(t) - len(strings.TrimLeft(t, c))
		if n >= 3 {
			return strings.Repeat(c, n)
		}
	}
	return ""
}

// Toggle flips the checkbox on the given line and leaves every other byte
// of the body alone, line endings included.
func Toggle(body string, line int) (string, error) {
	lines := strings.Split(body, "\n")
	if line < 0 || line >= len(lines) {
		return "", fmt.Errorf("line %d is out of range", line)
	}
	isTask := false
	for _, t := range Parse(body) {
		if t.Line == line {
			isTask = true
		}
	}
	if !isTask {
		return "", fmt.Errorf("line %d is not a task", line)
	}
	l := lines[line]
	m := item.FindStringSubmatchIndex(strings.TrimSuffix(l, "\r"))
	box := "x"
	if l[m[4]] != ' ' {
		box = " "
	}
	lines[line] = l[:m[4]] + box + l[m[5]:]
	return strings.Join(lines, "\n"), nil
}
