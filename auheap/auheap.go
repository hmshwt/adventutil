// Package auheap provides a generic min/max priority queue backed by the
// standard library's container/heap.
//
// The au prefix follows the aumath convention: the plain name would collide
// with stdlib container/heap when both are imported.
//
// Comparisons follow the slices.SortFunc / cmp.Compare mental model: a
// negative result means a comes first. For ordered element types, pass
// cmp.Compare directly:
//
//	h := auheap.NewMin(cmp.Compare[int])
//	h.Push(3, 1, 2)
//	h.Pop() // 1
package auheap

import (
	"container/heap"
	"iter"
)

// Heap is a priority queue: Pop removes the smallest element (NewMin) or the
// largest element (NewMax) according to the comparator. All heap mechanics
// (sift up/down, Init, Fix) come from stdlib container/heap; Heap only adds
// the typed wrapper.
//
// A Heap must be built with NewMin, NewMax, MakeMin, or MakeMax: the zero
// value has no comparator and panics on first use. Methods use pointer
// receivers; a nil *Heap panics like any nil pointer. Heap is not safe for
// concurrent use.
type Heap[T any] struct {
	data []T
	cmp  func(a, b T) int
	hp   heap.Interface
}

// adapter implements heap.Interface for a Heap, giving stdlib
// container/heap the access it needs without exposing Push(any)/Pop() any on
// the public API.
type adapter[T any] struct {
	h *Heap[T]
}

func (a adapter[T]) Len() int { return len(a.h.data) }
func (a adapter[T]) Less(i, j int) bool {
	return a.h.cmp(a.h.data[i], a.h.data[j]) < 0
}
func (a adapter[T]) Swap(i, j int) {
	a.h.data[i], a.h.data[j] = a.h.data[j], a.h.data[i]
}
func (a adapter[T]) Push(x any) { a.h.data = append(a.h.data, x.(T)) }
func (a adapter[T]) Pop() any {
	n := len(a.h.data)
	v := a.h.data[n-1]
	var zero T
	a.h.data[n-1] = zero
	a.h.data = a.h.data[:n-1]
	return v
}

func reverse[T any](cmp func(a, b T) int) func(a, b T) int {
	return func(a, b T) int { return cmp(b, a) }
}

// NewMin returns a min-heap: Pop removes the smallest element by compare,
// seeded with items. compare follows the slices.SortFunc semantics: negative
// when a comes before b.
func NewMin[T any](compare func(a, b T) int, items ...T) *Heap[T] {
	h := &Heap[T]{data: append([]T(nil), items...), cmp: compare}
	h.hp = adapter[T]{h: h}
	heap.Init(h.hp)
	return h
}

// NewMax returns a max-heap: Pop removes the largest element by compare,
// seeded with items. compare follows the slices.SortFunc semantics: negative
// when a comes before b.
func NewMax[T any](compare func(a, b T) int, items ...T) *Heap[T] {
	return NewMin(reverse(compare), items...)
}

// MakeMin returns an empty min-heap whose backing array has room for
// capacity items without reallocating.
func MakeMin[T any](capacity int, compare func(a, b T) int) *Heap[T] {
	h := NewMin(compare)
	h.data = make([]T, 0, capacity)
	return h
}

// MakeMax returns an empty max-heap whose backing array has room for
// capacity items without reallocating.
func MakeMax[T any](capacity int, compare func(a, b T) int) *Heap[T] {
	return MakeMin(capacity, reverse(compare))
}

// Len returns the number of items in the heap.
func (h *Heap[T]) Len() int {
	return len(h.data)
}

// IsEmpty reports whether the heap has no items.
func (h *Heap[T]) IsEmpty() bool {
	return len(h.data) == 0
}

// Push puts items on the heap, restoring the heap order.
func (h *Heap[T]) Push(items ...T) {
	for _, item := range items {
		heap.Push(h.hp, item)
	}
}

// Pop removes and returns the smallest (NewMin) or largest (NewMax) item,
// and true. It returns the zero value and false when the heap is empty.
func (h *Heap[T]) Pop() (T, bool) {
	if len(h.data) == 0 {
		var zero T
		return zero, false
	}
	v := heap.Pop(h.hp).(T)
	return v, true
}

// MustPop removes and returns the smallest (NewMin) or largest (NewMax)
// item. It panics if the heap is empty, so only use it where the invariant is
// already known.
func (h *Heap[T]) MustPop() T {
	v, ok := h.Pop()
	if !ok {
		panic("auheap.MustPop: heap is empty")
	}
	return v
}

// Peek returns the smallest (NewMin) or largest (NewMax) item without
// removing it, and true. It returns the zero value and false when the heap is
// empty.
func (h *Heap[T]) Peek() (T, bool) {
	if len(h.data) == 0 {
		var zero T
		return zero, false
	}
	return h.data[0], true
}

// MustPeek returns the smallest (NewMin) or largest (NewMax) item without
// removing it. It panics if the heap is empty, so only use it where the
// invariant is already known.
func (h *Heap[T]) MustPeek() T {
	v, ok := h.Peek()
	if !ok {
		panic("auheap.MustPeek: heap is empty")
	}
	return v
}

// Clear removes all items, keeping the backing array for reuse.
func (h *Heap[T]) Clear() {
	clear(h.data)
	h.data = h.data[:0]
}

// Clone returns a copy of h with the same direction and items. The result
// shares no backing array with h.
func (h *Heap[T]) Clone() *Heap[T] {
	data := make([]T, len(h.data))
	copy(data, h.data)
	c := &Heap[T]{data: data, cmp: h.cmp}
	c.hp = adapter[T]{h: c}
	return c
}

// Drain yields every remaining item in pop order and consumes the heap. It
// stops early when yield returns false, leaving the not-yet-yielded items in
// the heap. Use it for k-smallest / k-largest patterns:
//
//	count := 0
//	for v := range h.Drain() {
//		process(v)
//		count++
//		if count == 10 {
//			break // heap keeps the rest
//		}
//	}
func (h *Heap[T]) Drain() iter.Seq[T] {
	return func(yield func(T) bool) {
		for {
			v, ok := h.Pop()
			if !ok || !yield(v) {
				return
			}
		}
	}
}
