// Package parse provides panicking helpers for puzzle input parsing, where a
// malformed input is a programmer error and an error return would only be
// Must-ed away anyway.
//
// Lines pairs with the grid constructors:
//
//	g, err := grid.FromStrings(parse.Lines("day_1/task.input"), mapping)
//
// The extraction helpers complement the stdlib splitting functions: Ints,
// IntFields, and SplitInts pull numbers out of a line, and FindGroups,
// Groups, and GroupsAll pull regex capture groups out of it, so multi-shape
// lines dispatch with FindGroups and convert known shapes with Groups:
//
//	if g, ok := parse.FindGroups(line, `(\w+) is at (-?\d+),(-?\d+)`); ok { ... }
//	g := parse.Groups(line, `move (\d+) from (\d+) to (\d+)`)
package parse

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Must panics with err when err is non-nil and returns value otherwise.
func Must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

// MustAtoi parses s as a base-10 integer, panicking on malformed input.
func MustAtoi(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		panic(fmt.Sprintf("parse.MustAtoi: %q: %v", s, err))
	}
	return v
}

// MustByteToDigit returns the numeric value of an ASCII digit byte. It
// panics if b is outside '0'..'9'.
func MustByteToDigit(b byte) int {
	if b < '0' || b > '9' {
		panic(fmt.Sprintf("parse.MustByteToDigit: not a digit: %q", rune(b)))
	}
	return int(b - '0')
}

// Lines returns the lines of the file at path, tolerating a single trailing
// \r per line (CRLF files) and stripping the single trailing newline at EOF.
// Interior blank lines are preserved; an empty file yields no lines. It
// panics if the file cannot be read.
func Lines(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(fmt.Errorf("parse.Lines: %w", err))
	}
	if len(data) == 0 {
		return nil
	}
	text := strings.TrimSuffix(string(data), "\n")
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSuffix(line, "\r")
	}
	return lines
}
