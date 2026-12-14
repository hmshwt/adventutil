package parse

// Number extraction helpers. These complement the stdlib splitting
// functions: Ints pulls numbers out of a line without caring about the
// surrounding shape, while IntFields and SplitInts are strict, converting
// exactly the parts the caller's format promises.

import (
	"strings"
)

// Ints returns every integer token in s in order. A leading - or + binds to
// a number only when it does not follow a digit, so range strings stay
// intact while negatives parse:
//
//	parse.Ints("2-4,6-8")   // [2 4 6 8]
//	parse.Ints("x=-5, y=3") // [-5 3]
//
// Numbers beyond the int range wrap silently, like Abs over the int
// minimum. Scanning never fails: a string without integers yields nil.
func Ints(s string) []int {
	var out []int
	for i := 0; i < len(s); {
		neg := false
		start := i
		if c := s[i]; c == '-' || c == '+' {
			if signBinds(s, i) {
				neg = c == '-'
				i++
			}
		}
		if i >= len(s) || s[i] < '0' || s[i] > '9' {
			i = start + 1
			continue
		}
		v := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			v = v*10 + int(s[i]-'0')
			i++
		}
		if neg {
			v = -v
		}
		out = append(out, v)
	}
	return out
}

// signBinds reports whether the sign at s[i] is part of the number that
// follows it: the next byte must be a digit and the previous byte must not
// be, so "2-4" splits while "x=-5" keeps its negative.
func signBinds(s string, i int) bool {
	if i+1 >= len(s) || s[i+1] < '0' || s[i+1] > '9' {
		return false
	}
	return i == 0 || s[i-1] < '0' || s[i-1] > '9'
}

// IntFields splits s on whitespace and parses every field as an integer,
// panicking on the first malformed field. Repeated whitespace is skipped,
// like strings.Fields:
//
//	parse.IntFields("  17 42 99") // [17 42 99]
func IntFields(s string) []int {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return nil
	}
	out := make([]int, len(fields))
	for i, f := range fields {
		out[i] = MustAtoi(f)
	}
	return out
}

// SplitInts splits s on sep and parses every part as an integer, panicking
// on the first malformed part. Unlike Ints it is strict: every part between
// separators must be a complete integer. Parts are trimmed, so "3, 4" is
// accepted, and an empty s is one empty part, which panics:
//
//	parse.SplitInts("3,4,3,1,2", ",") // [3 4 3 1 2]
func SplitInts(s, sep string) []int {
	parts := strings.Split(s, sep)
	out := make([]int, len(parts))
	for i, part := range parts {
		out[i] = MustAtoi(strings.TrimSpace(part))
	}
	return out
}
