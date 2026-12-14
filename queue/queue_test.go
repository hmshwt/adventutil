package queue_test

import (
	"runtime"
	"slices"
	"testing"
	"weak"

	"go.krafteer.com/adventutil/internal/testutil"
	"go.krafteer.com/adventutil/queue"
)

func TestQueueFIFO(t *testing.T) {
	q := queue.New(1, 2, 3)
	if q.Len() != 3 || q.IsEmpty() {
		t.Fatalf("expected Len 3, got %d", q.Len())
	}
	if v, ok := q.Peek(); !ok || v != 1 {
		t.Fatalf("expected Peek to return front, got %d, %v", v, ok)
	}
	for want := 1; want <= 3; want++ {
		v, ok := q.Pop()
		if !ok || v != want {
			t.Fatalf("expected FIFO pop order 1,2,3, got %d, %v", v, ok)
		}
	}
	if _, ok := q.Pop(); ok {
		t.Fatal("expected Pop on drained queue to fail")
	}
}

func TestQueueZeroValueUsable(t *testing.T) {
	var q queue.Queue[int]
	if !q.IsEmpty() || q.Len() != 0 {
		t.Fatal("expected zero value to behave as empty queue")
	}
	if _, ok := q.Pop(); ok {
		t.Fatal("expected Pop on zero value to fail")
	}
	if _, ok := q.Peek(); ok {
		t.Fatal("expected Peek on zero value to fail")
	}
	q.Push(1)
	if q.MustPop() != 1 {
		t.Fatal("expected Push/Pop to work on zero value")
	}
}

func TestQueueMake(t *testing.T) {
	q := queue.Make[int](100)
	if !q.IsEmpty() {
		t.Fatal("expected Make to return an empty queue")
	}
	q.Push(1)
	if q.Len() != 1 || q.MustPeek() != 1 {
		t.Fatal("expected Make result to be usable")
	}
}

func TestQueueMustPanicsOnEmpty(t *testing.T) {
	q := queue.New[int]()
	testutil.MustPanic(t, "MustPop on empty", func() { _ = q.MustPop() })
	testutil.MustPanic(t, "MustPeek on empty", func() { _ = q.MustPeek() })
}

func TestQueueClone(t *testing.T) {
	q := queue.New(1, 2)
	c := q.Clone()
	c.Push(3)
	q.Pop()
	if got := q.Into(nil); !slices.Equal(got, []int{2}) {
		t.Fatalf("expected clone to share no backing array, original now %v", got)
	}
	if got := c.Into(nil); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("expected clone to be independent, got %v", got)
	}
}

func TestQueueClear(t *testing.T) {
	q := queue.New(1, 2, 3)
	q.Clear()
	if !q.IsEmpty() {
		t.Fatal("expected Clear to empty the queue")
	}
	q.Push(7)
	if q.MustPop() != 7 {
		t.Fatal("expected queue to be usable after Clear")
	}
}

func TestQueueSeqAndInto(t *testing.T) {
	q := queue.New(1, 2, 3)

	var got []int
	for v := range q.Seq() {
		got = append(got, v)
	}
	if !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("expected Seq in pop order, got %v", got)
	}
	if q.Len() != 3 {
		t.Fatalf("expected Seq to not consume the queue, Len %d", q.Len())
	}

	count := 0
	for range q.Seq() {
		count++
		break
	}
	if count != 1 {
		t.Fatalf("expected Seq to stop early on break, ran %d times", count)
	}

	buf := make([]int, 0, 3)
	buf = q.Into(buf)
	if !slices.Equal(buf, []int{1, 2, 3}) {
		t.Fatalf("unexpected Into contents: %v", buf)
	}
	buf = q.Into(buf)
	if !slices.Equal(buf, []int{1, 2, 3}) {
		t.Fatalf("expected Into to reset dst, got %v", buf)
	}
}

func TestDequeBothEnds(t *testing.T) {
	d := queue.NewDeque(2, 3)
	d.PushFront(1)
	d.PushBack(4, 5)
	if got := d.Into(nil); !slices.Equal(got, []int{1, 2, 3, 4, 5}) {
		t.Fatalf("unexpected deque order: %v", got)
	}
	if v := d.MustPopFront(); v != 1 {
		t.Fatalf("expected PopFront 1, got %d", v)
	}
	if v := d.MustPopBack(); v != 5 {
		t.Fatalf("expected PopBack 5, got %d", v)
	}
	if v, ok := d.PeekFront(); !ok || v != 2 {
		t.Fatalf("expected PeekFront 2, got %d, %v", v, ok)
	}
	if v, ok := d.PeekBack(); !ok || v != 4 {
		t.Fatalf("expected PeekBack 4, got %d, %v", v, ok)
	}
	if d.Len() != 3 {
		t.Fatalf("expected Len 3, got %d", d.Len())
	}

	empty := queue.NewDeque[int]()
	testutil.MustPanic(t, "MustPopFront on empty", func() { _ = empty.MustPopFront() })
	testutil.MustPanic(t, "MustPopBack on empty", func() { _ = empty.MustPopBack() })
	testutil.MustPanic(t, "MustPeekFront on empty", func() { _ = empty.MustPeekFront() })
	testutil.MustPanic(t, "MustPeekBack on empty", func() { _ = empty.MustPeekBack() })
}

func TestDequeZeroValueUsable(t *testing.T) {
	var d queue.Deque[int]
	if !d.IsEmpty() || d.Len() != 0 {
		t.Fatal("expected zero value to behave as empty deque")
	}
	if _, ok := d.PopFront(); ok {
		t.Fatal("expected PopFront on zero value to fail")
	}
	if _, ok := d.PopBack(); ok {
		t.Fatal("expected PopBack on zero value to fail")
	}
	d.PushFront(1)
	d.PushBack(2)
	if d.MustPopFront() != 1 || d.MustPopBack() != 2 {
		t.Fatal("expected PushFront/PushBack to work on zero value")
	}
}

func TestDequePushFrontGrows(t *testing.T) {
	d := queue.NewDeque[int]()
	for i := 1; i <= 50; i++ {
		d.PushFront(i)
	}
	for want := 50; want >= 1; want-- {
		if v := d.MustPopFront(); v != want {
			t.Fatalf("expected PopFront %d, got %d", want, v)
		}
	}
	if !d.IsEmpty() {
		t.Fatal("expected drained deque to be empty")
	}
}

func TestDequePopFrontReclaimsSpace(t *testing.T) {
	d := queue.MakeDeque[int](0)
	for i := range 1000 {
		d.PushBack(i)
	}
	for range 900 {
		d.PopFront()
	}
	if d.Len() != 100 {
		t.Fatalf("expected Len 100 after pops, got %d", d.Len())
	}
	for i := 900; i < 1000; i++ {
		if v := d.MustPopFront(); v != i {
			t.Fatalf("expected item %d, got %d", i, v)
		}
	}
	if !d.IsEmpty() {
		t.Fatal("expected drained deque to be empty")
	}
}

func TestDequePushFrontOrder(t *testing.T) {
	d := queue.NewDeque[int](10, 20)
	d.PushFront(100, 200)
	if got := slices.Collect(d.Seq()); !slices.Equal(got, []int{100, 200, 10, 20}) {
		t.Fatalf("expected PushFront arguments to keep their order at the front, got %v", got)
	}
}

func TestDequePopFrontReleasesItems(t *testing.T) {
	const n = 64
	d := queue.NewDeque[*int]()
	keep := make([]weak.Pointer[int], n)
	for i := range n {
		v := 1000 + i
		p := &v
		keep[i] = weak.Make(p)
		d.PushBack(p)
	}
	for range n {
		if _, ok := d.PopFront(); !ok {
			t.Fatal("expected item from PopFront")
		}
	}
	if !d.IsEmpty() {
		t.Fatal("expected drained deque to be empty")
	}
	runtime.GC()
	runtime.GC()
	for i, w := range keep {
		if w.Value() != nil {
			t.Fatalf("popped item %d still reachable: compaction must zero vacated slots", i)
		}
	}
	runtime.KeepAlive(d)
}

func TestDequeCloneAndClear(t *testing.T) {
	d := queue.NewDeque(1, 2)
	c := d.Clone()
	c.PushBack(3)
	d.Clear()
	if !d.IsEmpty() {
		t.Fatal("expected Clear to empty the deque")
	}
	if got := c.Into(nil); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("expected clone to be independent, got %v", got)
	}
}
