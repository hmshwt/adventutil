package bitset_test

import (
	"testing"

	"go.krafteer.com/adventutil/bitset"
	"go.krafteer.com/adventutil/internal/testutil"
)

// zeroAllocCases is the single source of truth for bitset's zero-allocation
// claims: TestZeroAllocations enforces it and TestZeroAllocDocs publishes it.
func buildZeroAllocCases() []testutil.AllocCase {
	a := bitset.New(1, 5, 9, 40, 63)
	b := bitset.New(5, 7, 40)

	return []testutil.AllocCase{
		{Name: "Has", Scenario: "member present", Fn: func() { a.Has(5) }},
		{Name: "Len", Scenario: "popcount", Fn: func() { a.Len() }},
		{Name: "IsEmpty", Scenario: "non-empty set", Fn: func() { a.IsEmpty() }},
		{Name: "Union", Scenario: "two sets", Fn: func() { a.Union(b) }},
		{Name: "Intersect", Scenario: "two sets", Fn: func() { a.Intersect(b) }},
		{Name: "Difference", Scenario: "two sets", Fn: func() { a.Difference(b) }},
		{Name: "SymmetricDifference", Scenario: "two sets", Fn: func() { a.SymmetricDifference(b) }},
		{Name: "Equal", Scenario: "two sets", Fn: func() { a.Equal(b) }},
		{Name: "IsSubset", Scenario: "two sets", Fn: func() { a.IsSubset(b) }},
		{Name: "IsSuperset", Scenario: "two sets", Fn: func() { a.IsSuperset(b) }},
		{Name: "Overlaps", Scenario: "two sets", Fn: func() { a.Overlaps(b) }},
		{Name: "Disjoint", Scenario: "two sets", Fn: func() { a.Disjoint(b) }},
		{Name: "HasAll", Scenario: "two present positions", Fn: func() { a.HasAll(1, 5) }},
		{Name: "HasAny", Scenario: "one present, one absent position", Fn: func() { a.HasAny(7, 9) }},
		{Name: "IsProperSubset", Scenario: "two sets", Fn: func() { a.IsProperSubset(b) }},
		{Name: "IsProperSuperset", Scenario: "two sets", Fn: func() { a.IsProperSuperset(b) }},
		{Name: "Bits", Scenario: "raw word", Fn: func() { a.Bits() }},
		{Name: "FromBits", Scenario: "raw word literal", Fn: func() { bitset.FromBits(5) }},
		{Name: "ShiftLeft", Scenario: "by 3", Fn: func() { a.ShiftLeft(3) }},
		{Name: "ShiftRight", Scenario: "by 3", Fn: func() { a.ShiftRight(3) }},
		{Name: "Rotate", Scenario: "by 3", Fn: func() { a.Rotate(3) }},
		{Name: "Min", Scenario: "lowest present position", Fn: func() { a.Min() }},
		{Name: "Max", Scenario: "highest present position", Fn: func() { a.Max() }},
		{Name: "Add", Scenario: "two new positions", Fn: func() { a.Add(2, 3) }},
		{Name: "Remove", Scenario: "one present position", Fn: func() { a.Remove(1) }},
		{Name: "Seq", Scenario: "iterate positions", Fn: func() {
			for p := range a.Seq() {
				_ = p
			}
		}},
	}
}

var zeroAllocCases = buildZeroAllocCases()

func TestZeroAllocations(t *testing.T) {
	testutil.RunAllocCases(t, zeroAllocCases)
}

func TestZeroAllocDocs(t *testing.T) {
	testutil.CheckAllocDocs(t, "bitset", zeroAllocCases, "zero_alloc.golden.md")
}
