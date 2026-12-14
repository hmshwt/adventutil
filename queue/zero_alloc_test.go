package queue_test

import (
	"testing"

	"go.krafteer.com/adventutil/internal/testutil"
	"go.krafteer.com/adventutil/queue"
)

// zeroAllocCases is the single source of truth for queue's zero-allocation
// claims: TestZeroAllocations enforces it and TestZeroAllocDocs publishes it.
func buildZeroAllocCases() []testutil.AllocCase {
	q := queue.Make[int](8)
	qbuf := make([]int, 0, 8)

	d := queue.MakeDeque[int](8)
	dbuf := make([]int, 0, 8)

	return []testutil.AllocCase{
		{Name: "Queue Push", Scenario: "one item into a pre-sized queue", Fn: func() {
			q.Push(1)
		}},
		{Name: "Queue Push many", Scenario: "four items at once", Fn: func() {
			q.Push(1, 2, 3, 4)
		}},
		{Name: "Queue Pop", Scenario: "push then pop", Fn: func() {
			q.Push(1)
			q.Pop()
		}},
		{Name: "Queue Peek", Scenario: "push then peek", Fn: func() {
			q.Push(1)
			q.Peek()
		}},
		{Name: "Queue Len", Scenario: "length query", Fn: func() {
			_ = q.Len()
		}},
		{Name: "Queue IsEmpty", Scenario: "emptiness query", Fn: func() {
			_ = q.IsEmpty()
		}},
		{Name: "Queue Seq", Scenario: "front-to-back iteration", Fn: func() {
			for range q.Seq() {
			}
		}},
		{Name: "Queue Into", Scenario: "into a caller buffer with capacity", Fn: func() {
			qbuf = q.Into(qbuf)
		}},

		{Name: "Deque PushBack", Scenario: "one item at the back", Fn: func() {
			d.PushBack(1)
		}},
		{Name: "Deque PushFront", Scenario: "push front then pop front", Fn: func() {
			d.PushFront(1)
			d.PopFront()
		}},
		{Name: "Deque PopBack", Scenario: "push back then pop back", Fn: func() {
			d.PushBack(1)
			d.PopBack()
		}},
		{Name: "Deque PeekFront", Scenario: "push back then peek front", Fn: func() {
			d.PushBack(1)
			d.PeekFront()
		}},
		{Name: "Deque PeekBack", Scenario: "push back then peek back", Fn: func() {
			d.PushBack(1)
			d.PeekBack()
		}},
		{Name: "Deque Seq", Scenario: "front-to-back iteration", Fn: func() {
			for range d.Seq() {
			}
		}},
		{Name: "Deque Into", Scenario: "into a caller buffer with capacity", Fn: func() {
			dbuf = d.Into(dbuf)
		}},
	}
}

var zeroAllocCases = buildZeroAllocCases()

func TestZeroAllocations(t *testing.T) {
	testutil.RunAllocCases(t, zeroAllocCases)
}

func TestZeroAllocDocs(t *testing.T) {
	testutil.CheckAllocDocs(t, "queue", zeroAllocCases, "zero_alloc.golden.md")
}
