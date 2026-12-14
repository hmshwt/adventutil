package stack_test

import (
	"testing"

	"go.krafteer.com/adventutil/internal/testutil"
	"go.krafteer.com/adventutil/stack"
)

// zeroAllocCases is the single source of truth for stack's zero-allocation
// claims: TestZeroAllocations enforces it and TestZeroAllocDocs publishes it.
func buildZeroAllocCases() []testutil.AllocCase {
	s := stack.Make[int](8)
	buf := make([]int, 0, 8)

	return []testutil.AllocCase{
		{Name: "Push", Scenario: "one item into a pre-sized stack", Fn: func() {
			s.Push(1)
		}},
		{Name: "Push many", Scenario: "four items at once", Fn: func() {
			s.Push(1, 2, 3, 4)
		}},
		{Name: "Pop", Scenario: "push then pop", Fn: func() {
			s.Push(1)
			s.Pop()
		}},
		{Name: "Peek", Scenario: "push then peek", Fn: func() {
			s.Push(1)
			s.Peek()
		}},
		{Name: "Len", Scenario: "length query", Fn: func() {
			_ = s.Len()
		}},
		{Name: "IsEmpty", Scenario: "emptiness query", Fn: func() {
			_ = s.IsEmpty()
		}},
		{Name: "Seq", Scenario: "pop-order iteration", Fn: func() {
			for range s.Seq() {
			}
		}},
		{Name: "Into", Scenario: "into a caller buffer with capacity", Fn: func() {
			buf = s.Into(buf)
		}},
	}
}

var zeroAllocCases = buildZeroAllocCases()

func TestZeroAllocations(t *testing.T) {
	testutil.RunAllocCases(t, zeroAllocCases)
}

func TestZeroAllocDocs(t *testing.T) {
	testutil.CheckAllocDocs(t, "stack", zeroAllocCases, "zero_alloc.golden.md")
}
