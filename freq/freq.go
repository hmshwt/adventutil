// Package freq provides frequency counting helpers for puzzle work.
//
// The results are plain maps, so everything from the stdlib maps and slices
// packages applies:
//
//	counts := freq.Count(input)
//	item, n := freq.Max(counts, '.') // most common value, ignoring '.'
package freq

import "iter"

// Count returns how many times each value occurs in data.
func Count[T comparable](data []T) map[T]int {
	counts := make(map[T]int)
	for _, v := range data {
		counts[v]++
	}
	return counts
}

// CountSeq returns how many times each value occurs in seq, consuming it.
//
//	counts := freq.CountSeq(g.RowSeq(3))
func CountSeq[T comparable](seq iter.Seq[T]) map[T]int {
	counts := make(map[T]int)
	for v := range seq {
		counts[v]++
	}
	return counts
}

// Max returns the most frequent value in counts and its count. Values in
// skip are excluded (typically a background value such as '.'). Entries with
// a count of zero or less are ignored, and which of equally frequent values
// wins is unspecified (map iteration order). It returns the zero value and 0
// when no entry qualifies.
func Max[T comparable](counts map[T]int, skip ...T) (T, int) {
	return extreme(counts, true, skip)
}

// Min returns the least frequent value in counts and its count. Values in
// skip are excluded, entries with a count of zero or less are ignored, and
// which of equally infrequent values wins is unspecified (map iteration
// order). It returns the zero value and 0 when no entry qualifies.
func Min[T comparable](counts map[T]int, skip ...T) (T, int) {
	return extreme(counts, false, skip)
}

func extreme[T comparable](counts map[T]int, wantMax bool, skip []T) (T, int) {
	var best T
	bestCount := 0
	if len(skip) == 0 {
		for v, n := range counts {
			if n <= 0 {
				continue
			}
			if better(n, bestCount, wantMax) {
				best, bestCount = v, n
			}
		}
		return best, bestCount
	}
	skipped := make(map[T]struct{}, len(skip))
	for _, v := range skip {
		skipped[v] = struct{}{}
	}
	for v, n := range counts {
		if n <= 0 {
			continue
		}
		if _, excluded := skipped[v]; excluded {
			continue
		}
		if better(n, bestCount, wantMax) {
			best, bestCount = v, n
		}
	}
	return best, bestCount
}

func better(n, bestCount int, wantMax bool) bool {
	if bestCount == 0 {
		return true
	}
	if wantMax {
		return n > bestCount
	}
	return n < bestCount
}
