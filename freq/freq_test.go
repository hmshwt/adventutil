package freq_test

import (
	"slices"
	"testing"

	"go.krafteer.com/adventutil/freq"
)

func TestCount(t *testing.T) {
	counts := freq.Count([]byte("abracadabra"))
	if counts['a'] != 5 || counts['b'] != 2 || counts['r'] != 2 || counts['c'] != 1 || counts['d'] != 1 {
		t.Fatalf("unexpected counts: %v", counts)
	}
	if len(counts) != 5 {
		t.Fatalf("expected 5 distinct values, got %d", len(counts))
	}
	if empty := freq.Count[string](nil); len(empty) != 0 {
		t.Fatalf("expected empty counts for empty input, got %v", empty)
	}
}

func TestCountSeq(t *testing.T) {
	counts := freq.CountSeq(slices.Values([]int{1, 2, 2, 3, 3, 3}))
	if counts[1] != 1 || counts[2] != 2 || counts[3] != 3 || len(counts) != 3 {
		t.Fatalf("unexpected counts: %v", counts)
	}
}

func TestMax(t *testing.T) {
	counts := map[rune]int{'a': 5, 'b': 2, 'c': 5, 'd': 1}

	item, n := freq.Max(counts)
	if n != 5 || (item != 'a' && item != 'c') {
		t.Fatalf("expected one of the tied maxima, got %q, %d", item, n)
	}

	item, n = freq.Max(counts, 'a', 'c')
	if item != 'b' || n != 2 {
		t.Fatalf("expected 'b' after skipping maxima, got %q, %d", item, n)
	}

	if item, n = freq.Max(counts, 'a', 'b', 'c', 'd'); item != 0 || n != 0 {
		t.Fatalf("expected zero result when everything is skipped, got %q, %d", item, n)
	}

	if item, n = freq.Max(map[rune]int{}); item != 0 || n != 0 {
		t.Fatalf("expected zero result on empty counts, got %q, %d", item, n)
	}
}

func TestMin(t *testing.T) {
	counts := map[rune]int{'a': 5, 'b': 2, 'c': 2, 'd': 1}

	item, n := freq.Min(counts)
	if item != 'd' || n != 1 {
		t.Fatalf("expected 'd', got %q, %d", item, n)
	}

	item, n = freq.Min(counts, 'd')
	if n != 2 || (item != 'b' && item != 'c') {
		t.Fatalf("expected one of the tied minima, got %q, %d", item, n)
	}

	if item, n = freq.Min(map[rune]int{'a': 0, 'b': 3}); item != 'b' || n != 3 {
		t.Fatalf("expected zero-count entries to be ignored, got %q, %d", item, n)
	}
}
