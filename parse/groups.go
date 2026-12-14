package parse

// Regex capture-group helpers. These are the structured-token counterpart
// of the number extraction helpers: patterns arrive as strings and are
// compiled per call, which is irrelevant at puzzle scale; hot loops over
// thousands of lines can precompile with regexp.MustCompile and use the
// regexp API directly.

import (
	"fmt"
	"regexp"
)

// FindGroups returns the capture groups of the first match of pattern in s,
// in index order with the full match excluded, and reports success. It
// panics when pattern does not compile. Unmatched optional groups come back
// as empty strings. The non-failing shape dispatches multi-format lines:
//
//	if g, ok := parse.FindGroups(line, `(\w+) is at (-?\d+),(-?\d+)`); ok { ... }
func FindGroups(s, pattern string) ([]string, bool) {
	m := regexp.MustCompile(pattern).FindStringSubmatch(s)
	if m == nil {
		return nil, false
	}
	return m[1:], true
}

// Groups returns the capture groups of the first match of pattern in s and
// panics when it does not match, for lines whose shape is already known:
//
//	g := parse.Groups(line, `move (\d+) from (\d+) to (\d+)`)
//
// All other conventions match FindGroups.
func Groups(s, pattern string) []string {
	g, ok := FindGroups(s, pattern)
	if !ok {
		panic(fmt.Sprintf("parse.Groups: %q does not match %q", s, pattern))
	}
	return g
}

// GroupsAll returns the capture groups of every match of pattern in s, one
// slice per match, or nil when there are no matches. It panics when pattern
// does not compile:
//
//	for _, g := range parse.GroupsAll(s, `mul\((\d+),(\d+)\)`) { ... }
func GroupsAll(s, pattern string) [][]string {
	matches := regexp.MustCompile(pattern).FindAllStringSubmatch(s, -1)
	if matches == nil {
		return nil
	}
	out := make([][]string, len(matches))
	for i, m := range matches {
		out[i] = m[1:]
	}
	return out
}
