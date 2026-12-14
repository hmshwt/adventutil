package interval_test

import (
	"testing"

	"go.krafteer.com/adventutil/internal/testutil"
	"go.krafteer.com/adventutil/interval"
)

// zeroAllocCases is the single source of truth for interval's zero-allocation
// claims: TestZeroAllocations enforces it and TestZeroAllocDocs publishes it.
func buildZeroAllocCases() []testutil.AllocCase {
	r := interval.New(interval.Span[int]{1, 100}, interval.Span[int]{200, 300}, interval.Span[int]{400, 500})
	o := interval.New(interval.Span[int]{150, 250})
	s := interval.Span[int]{210, 260}

	return []testutil.AllocCase{
		{Name: "Contains sweep", Scenario: "binary search over 0..600 step 7", Fn: func() {
			for v := 0; v < 600; v += 7 {
				r.Contains(v)
			}
		}},
		{Name: "OverlapsSpan", Scenario: "one span against the ranges", Fn: func() {
			r.OverlapsSpan(s)
		}},
		{Name: "ContainsSpan", Scenario: "one span against the ranges", Fn: func() {
			r.ContainsSpan(s)
		}},
		{Name: "Overlaps", Scenario: "two range sets", Fn: func() {
			r.Overlaps(o)
		}},
		{Name: "IsSubset", Scenario: "two range sets", Fn: func() {
			r.IsSubset(o)
		}},
		{Name: "Equal", Scenario: "two range sets", Fn: func() {
			r.Equal(o)
		}},
		{Name: "Len", Scenario: "counted without enumerating", Fn: func() {
			r.Len()
		}},
		{Name: "Min", Scenario: "lowest covered value", Fn: func() {
			_, _ = r.Min()
		}},
		{Name: "Max", Scenario: "highest covered value", Fn: func() {
			_, _ = r.Max()
		}},
		{Name: "IsEmpty", Scenario: "non-empty ranges", Fn: func() {
			_ = r.IsEmpty()
		}},
	}
}

var zeroAllocCases = buildZeroAllocCases()

func TestZeroAllocations(t *testing.T) {
	testutil.RunAllocCases(t, zeroAllocCases)
}

func TestZeroAllocDocs(t *testing.T) {
	testutil.CheckAllocDocs(t, "interval", zeroAllocCases, "zero_alloc.golden.md")
}
