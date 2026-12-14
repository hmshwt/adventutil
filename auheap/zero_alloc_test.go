package auheap_test

import (
	"cmp"
	"testing"

	"go.krafteer.com/adventutil/auheap"
	"go.krafteer.com/adventutil/internal/testutil"
)

var allocHeap = auheap.NewMin(cmp.Compare[int], 1, 2, 3)

// zeroAllocCases is the single source of truth for auheap's zero-allocation
// claims: TestZeroAllocations enforces it and TestZeroAllocDocs publishes it.
//
// Push and Pop are deliberately excluded: they cross into stdlib
// container/heap through the any-based heap.Interface, which boxes elements
// at that boundary when the heap escapes. That is the cost of reusing stdlib
// heap mechanics; the benchmarks document it.
var zeroAllocCases = []testutil.AllocCase{
	{Name: "Len", Scenario: "length query", Fn: func() {
		_ = allocHeap.Len()
	}},
	{Name: "IsEmpty", Scenario: "emptiness query", Fn: func() {
		_ = allocHeap.IsEmpty()
	}},
	{Name: "Peek", Scenario: "top element without consuming", Fn: func() {
		_, _ = allocHeap.Peek()
	}},
}

func TestZeroAllocations(t *testing.T) {
	testutil.RunAllocCases(t, zeroAllocCases)
}

func TestZeroAllocDocs(t *testing.T) {
	testutil.CheckAllocDocs(t, "auheap", zeroAllocCases, "zero_alloc.golden.md")
}
