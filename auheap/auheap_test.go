package auheap_test

import (
	"cmp"
	"slices"
	"testing"

	"go.krafteer.com/adventutil/auheap"
	"go.krafteer.com/adventutil/internal/testutil"
)

func TestMinHeapPopsAscending(t *testing.T) {
	h := auheap.NewMin(cmp.Compare[int], 5, 1, 4, 2, 3)
	if h.Len() != 5 {
		t.Fatalf("expected Len 5, got %d", h.Len())
	}
	if v, ok := h.Peek(); !ok || v != 1 {
		t.Fatalf("expected Peek 1, got %d, %v", v, ok)
	}
	for want := 1; want <= 5; want++ {
		v, ok := h.Pop()
		if !ok || v != want {
			t.Fatalf("expected ascending pop %d, got %d, %v", want, v, ok)
		}
	}
	if _, ok := h.Pop(); ok {
		t.Fatal("expected Pop on drained heap to fail")
	}
}

func TestMaxHeapPopsDescending(t *testing.T) {
	h := auheap.NewMax(cmp.Compare[int], 5, 1, 4, 2, 3)
	for want := 5; want >= 1; want-- {
		v, ok := h.Pop()
		if !ok || v != want {
			t.Fatalf("expected descending pop %d, got %d, %v", want, v, ok)
		}
	}
}

func TestNewMinAfterPush(t *testing.T) {
	h := auheap.NewMin(cmp.Compare[int])
	h.Push(5, 1, 3)
	h.Push(2, 4)
	for want := 1; want <= 5; want++ {
		if v := h.MustPop(); v != want {
			t.Fatalf("expected pop %d, got %d", want, v)
		}
	}
}

func TestCustomComparator(t *testing.T) {
	type state struct {
		dist int
		node string
	}
	h := auheap.NewMin(func(a, b state) int { return cmp.Compare(a.dist, b.dist) })
	h.Push(state{10, "a"}, state{2, "b"}, state{7, "c"})
	if got := h.MustPop(); got.node != "b" || got.dist != 2 {
		t.Fatalf("expected nearest state, got %v", got)
	}
}

func TestMakeMin(t *testing.T) {
	h := auheap.MakeMin(100, cmp.Compare[int])
	if !h.IsEmpty() {
		t.Fatal("expected MakeMin to return an empty heap")
	}
	h.Push(3, 1)
	if h.MustPop() != 1 {
		t.Fatal("expected MakeMin result to be usable")
	}
	hm := auheap.MakeMax(100, cmp.Compare[int])
	hm.Push(1, 3)
	if hm.MustPop() != 3 {
		t.Fatal("expected MakeMax result to be usable")
	}
}

func TestMustPanicsOnEmpty(t *testing.T) {
	h := auheap.NewMin(cmp.Compare[int])
	testutil.MustPanic(t, "MustPop on empty", func() { _ = h.MustPop() })
	testutil.MustPanic(t, "MustPeek on empty", func() { _ = h.MustPeek() })
}

func TestZeroValuePanics(t *testing.T) {
	var h auheap.Heap[int]
	testutil.MustPanic(t, "Push on zero value", func() { h.Push(1) })
}

func TestClone(t *testing.T) {
	h := auheap.NewMin(cmp.Compare[int], 3, 1, 2)
	c := h.Clone()
	c.Push(0)
	h.Pop()
	if h.Len() != 2 || c.Len() != 4 {
		t.Fatalf("expected clone to share no backing array, lens %d/%d", h.Len(), c.Len())
	}
	for want := 0; want <= 3; want++ {
		if v := c.MustPop(); v != want {
			t.Fatalf("expected clone pop %d, got %d", want, v)
		}
	}
}

func TestClear(t *testing.T) {
	h := auheap.NewMin(cmp.Compare[int], 3, 1)
	h.Clear()
	if !h.IsEmpty() {
		t.Fatal("expected Clear to empty the heap")
	}
	h.Push(5, 2)
	if h.MustPop() != 2 {
		t.Fatal("expected heap to be usable after Clear")
	}
}

func TestDrain(t *testing.T) {
	h := auheap.NewMax(cmp.Compare[int], 5, 1, 4, 2, 3)

	var got []int
	for v := range h.Drain() {
		got = append(got, v)
	}
	if !slices.Equal(got, []int{5, 4, 3, 2, 1}) {
		t.Fatalf("expected Drain in pop order, got %v", got)
	}
	if !h.IsEmpty() {
		t.Fatalf("expected Drain to consume the heap, Len %d", h.Len())
	}

	h.Push(9, 7, 8)
	count := 0
	for range h.Drain() {
		count++
		break
	}
	if count != 1 || h.Len() != 2 {
		t.Fatalf("expected Drain to stop early on break, ran %d, Len %d", count, h.Len())
	}
}

func TestPeekNonDestructive(t *testing.T) {
	h := auheap.NewMin(cmp.Compare[int], 3, 1, 2)
	for range 3 {
		if v, ok := h.Peek(); !ok || v != 1 {
			t.Fatalf("expected stable Peek 1, got %d, %v", v, ok)
		}
	}
	if h.Len() != 3 {
		t.Fatalf("expected Peek to not consume, Len %d", h.Len())
	}
}
