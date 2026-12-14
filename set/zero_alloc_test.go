package set_test

import (
	"testing"

	"go.krafteer.com/adventutil/internal/testutil"
	"go.krafteer.com/adventutil/set"
)

// zeroAllocCases is the single source of truth for set's zero-allocation
// claims: TestZeroAllocations enforces it and TestZeroAllocDocs publishes it.
func buildZeroAllocCases() []testutil.AllocCase {
	s := set.New(1, 2, 3, 4, 5)
	s.Remove(1, 2, 3, 4) // leave one element so hit and miss paths differ
	buf := make([]int, 0, 8)

	return []testutil.AllocCase{
		{Name: "Has", Scenario: "member present", Fn: func() {
			_ = s.Has(5)
		}},
		{Name: "Has miss", Scenario: "member absent", Fn: func() {
			_ = s.Has(99)
		}},
		{Name: "Len", Scenario: "element count", Fn: func() {
			_ = s.Len()
		}},
		{Name: "IsEmpty", Scenario: "non-empty set", Fn: func() {
			_ = s.IsEmpty()
		}},
		{Name: "Add", Scenario: "insert then remove", Fn: func() {
			s.Add(9)
			s.Remove(9)
		}},
		{Name: "Remove", Scenario: "absent element", Fn: func() {
			s.Remove(99)
		}},
		{Name: "Pop", Scenario: "insert then pop", Fn: func() {
			s.Add(9)
			s.Pop()
		}},
		{Name: "Seq", Scenario: "iterate without consuming", Fn: func() {
			for range s.Seq() {
			}
		}},
		{Name: "ItemsInto", Scenario: "into a caller buffer with capacity", Fn: func() {
			buf = s.ItemsInto(buf)
		}},
		{Name: "Equal", Scenario: "against a one-element set", Fn: func() {
			_ = s.Equal(set.New(5))
		}},
		{Name: "IsSubset", Scenario: "against a one-element set", Fn: func() {
			_ = s.IsSubset(set.New(5))
		}},
	}
}

var zeroAllocCases = buildZeroAllocCases()

func TestZeroAllocations(t *testing.T) {
	testutil.RunAllocCases(t, zeroAllocCases)
}

func TestZeroAllocDocs(t *testing.T) {
	testutil.CheckAllocDocs(t, "set", zeroAllocCases, "zero_alloc.golden.md")
}
