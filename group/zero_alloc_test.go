package group_test

import (
	"testing"

	"go.krafteer.com/adventutil/group"
	"go.krafteer.com/adventutil/internal/testutil"
	"go.krafteer.com/adventutil/set"
)

// zeroAllocCases is the single source of truth for group's zero-allocation
// claims: TestZeroAllocations enforces it and TestZeroAllocDocs publishes it.
func buildZeroAllocCases() []testutil.AllocCase {
	// Steady state: Remove keeps the bucket's capacity and never empties it,
	// so the append in Add cannot grow the slice.
	m := map[byte][]int{'a': {1, 2, 3, 4}}
	group.Remove(m, 'a', 2)
	group.Remove(m, 'a', 4)

	setM := make(map[byte]*set.Set[int])
	group.AddSet(setM, 'a', 1)
	group.AddSet(setM, 'a', 2)

	return []testutil.AllocCase{
		{Name: "Has", Scenario: "present value", Fn: func() {
			group.Has(m, 'a', 1)
		}},
		{Name: "Add", Scenario: "into a bucket with spare capacity", Fn: func() {
			group.Add(m, 'a', 2)
		}},
		{Name: "Remove", Scenario: "present value", Fn: func() {
			group.Remove(m, 'a', 2)
		}},
		{Name: "Add and Remove", Scenario: "steady-state pair on one bucket", Fn: func() {
			group.Add(m, 'a', 2)
			group.Remove(m, 'a', 2)
		}},
		{Name: "Remove missing key", Scenario: "silent no-op", Fn: func() {
			group.Remove(m, 'b', 1)
		}},
		{Name: "HasSet", Scenario: "present value in a set bucket", Fn: func() {
			group.HasSet(setM, 'a', 1)
		}},
		{Name: "RemoveSet and AddSet", Scenario: "steady-state pair on one set bucket", Fn: func() {
			group.RemoveSet(setM, 'a', 2)
			group.AddSet(setM, 'a', 2)
		}},
		{Name: "RemoveSet missing key", Scenario: "silent no-op", Fn: func() {
			group.RemoveSet(setM, 'b', 1)
		}},
	}
}

var zeroAllocCases = buildZeroAllocCases()

func TestZeroAllocations(t *testing.T) {
	testutil.RunAllocCases(t, zeroAllocCases)
}

func TestZeroAllocDocs(t *testing.T) {
	testutil.CheckAllocDocs(t, "group", zeroAllocCases, "zero_alloc.golden.md")
}
