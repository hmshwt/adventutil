// Package queue provides generic FIFO queue and double-ended queue (deque)
// for puzzle work.
//
// The standard library has no queue type; importing "queue" does not shadow
// anything and keeps puzzle code reading naturally:
//
//	var frontier queue.Queue[grid.Point]
//	frontier.Push(start)
//
// Queue and Deque share one mechanism: a slice with a moving front index.
// Queue is a thin FIFO-only wrapper over Deque, so they always agree on
// semantics. The canonical item order is front-to-back (the order Pop
// removes): Seq and Into yield in that order without consuming, and New
// stores its arguments so the first argument ends up at the front.
package queue

import "iter"

// Deque is a double-ended queue backed by a slice with a moving front
// index.
//
// The zero value is an empty deque, ready to use. Methods use pointer
// receivers; a nil *Deque panics like any nil pointer. Deque is not safe for
// concurrent use.
type Deque[T any] struct {
	items []T
	head  int
}

// NewDeque returns a deque with items stored front-to-back, so the first
// argument ends up at the front.
func NewDeque[T any](items ...T) *Deque[T] {
	d := &Deque[T]{}
	d.PushBack(items...)
	return d
}

// MakeDeque returns an empty deque whose backing array has room for capacity
// items without reallocating.
func MakeDeque[T any](capacity int) *Deque[T] {
	return &Deque[T]{items: make([]T, 0, capacity)}
}

// Clone returns a copy of d with the same items. The result shares no
// backing array with d.
func (d *Deque[T]) Clone() *Deque[T] {
	items := make([]T, len(d.items))
	copy(items, d.items)
	return &Deque[T]{items: items, head: d.head}
}

// Len returns the number of items in the deque.
func (d *Deque[T]) Len() int {
	return len(d.items) - d.head
}

// IsEmpty reports whether the deque has no items.
func (d *Deque[T]) IsEmpty() bool {
	return d.Len() == 0
}

// Clear removes all items, zeroing them and keeping the backing array for
// reuse: refilling a cleared deque stays allocation-free. Drop the deque
// itself to release the memory.
func (d *Deque[T]) Clear() {
	clear(d.items)
	d.items = d.items[:0]
	d.head = 0
}

// PushBack puts items on the back of the deque, in order.
func (d *Deque[T]) PushBack(items ...T) {
	d.items = append(d.items, items...)
}

// PushFront puts items on the front of the deque, in order, so the first
// argument ends up at the very front. The arguments keep their order at the
// insertion point, like PushBack and slices.Insert.
func (d *Deque[T]) PushFront(items ...T) {
	grow := len(items) - d.head
	if grow <= 0 {
		start := d.head - len(items)
		copy(d.items[start:], items)
		d.head = start
		return
	}
	need := len(d.items) + len(items)
	freshCap := max(2*need, 8)
	gap := (freshCap - need) / 2
	fresh := make([]T, gap+need, freshCap)
	copy(fresh[gap:], items)
	copy(fresh[gap+len(items):], d.items[d.head:])
	d.items = fresh
	d.head = gap
}

// PopFront removes and returns the front item, and true. It returns the zero
// value and false when the deque is empty. Released slots are zeroed —
// including the tail vacated by compaction — so large deques do not pin
// references.
func (d *Deque[T]) PopFront() (T, bool) {
	n := len(d.items)
	if d.head >= n {
		var zero T
		return zero, false
	}
	v := d.items[d.head]
	var zero T
	d.items[d.head] = zero
	d.head++
	if d.head == n {
		d.items = d.items[:0]
		d.head = 0
	} else if d.head >= compactThreshold && 2*d.head >= n {
		copy(d.items, d.items[d.head:])
		clear(d.items[n-d.head : n])
		d.items = d.items[:n-d.head]
		d.head = 0
	}
	return v, true
}

// PopBack removes and returns the back item, and true. It returns the zero
// value and false when the deque is empty.
func (d *Deque[T]) PopBack() (T, bool) {
	n := len(d.items)
	if d.head >= n {
		var zero T
		return zero, false
	}
	v := d.items[n-1]
	var zero T
	d.items[n-1] = zero
	d.items = d.items[:n-1]
	return v, true
}

// PeekFront returns the front item without removing it, and true. It returns
// the zero value and false when the deque is empty.
func (d *Deque[T]) PeekFront() (T, bool) {
	if d.head >= len(d.items) {
		var zero T
		return zero, false
	}
	return d.items[d.head], true
}

// PeekBack returns the back item without removing it, and true. It returns
// the zero value and false when the deque is empty.
func (d *Deque[T]) PeekBack() (T, bool) {
	if d.head >= len(d.items) {
		var zero T
		return zero, false
	}
	return d.items[len(d.items)-1], true
}

// MustPopFront removes and returns the front item. It panics if the deque is
// empty, so only use it where the invariant is already known.
func (d *Deque[T]) MustPopFront() T {
	v, ok := d.PopFront()
	if !ok {
		panic("queue.MustPopFront: deque is empty")
	}
	return v
}

// MustPopBack removes and returns the back item. It panics if the deque is
// empty, so only use it where the invariant is already known.
func (d *Deque[T]) MustPopBack() T {
	v, ok := d.PopBack()
	if !ok {
		panic("queue.MustPopBack: deque is empty")
	}
	return v
}

// MustPeekFront returns the front item without removing it. It panics if the
// deque is empty, so only use it where the invariant is already known.
func (d *Deque[T]) MustPeekFront() T {
	v, ok := d.PeekFront()
	if !ok {
		panic("queue.MustPeekFront: deque is empty")
	}
	return v
}

// MustPeekBack returns the back item without removing it. It panics if the
// deque is empty, so only use it where the invariant is already known.
func (d *Deque[T]) MustPeekBack() T {
	v, ok := d.PeekBack()
	if !ok {
		panic("queue.MustPeekBack: deque is empty")
	}
	return v
}

// Seq yields the items front-to-back, in PopFront order, without consuming
// the deque. It stops early when yield returns false.
func (d *Deque[T]) Seq() iter.Seq[T] {
	return func(yield func(T) bool) {
		for i := d.head; i < len(d.items); i++ {
			if !yield(d.items[i]) {
				return
			}
		}
	}
}

// Into appends the items to dst[:0] front-to-back, in PopFront order,
// reusing dst's capacity so repeated calls with a large enough buffer
// allocate nothing.
func (d *Deque[T]) Into(dst []T) []T {
	return append(dst[:0], d.items[d.head:]...)
}

// compactThreshold avoids churning memmoves on small deques.
const compactThreshold = 32

// Queue is a FIFO queue. It is a thin FIFO-only wrapper over Deque: Push
// adds to the back, Pop and Peek work on the front, mirroring the Stack
// vocabulary so the two types are interchangeable in puzzle code.
//
// The zero value is an empty queue, ready to use. The canonical item order is
// front-to-back: Seq and Into yield in that order without consuming, and New
// stores its arguments so the first argument is popped first.
type Queue[T any] struct {
	d Deque[T]
}

// New returns a queue with items stored front-to-back, so the first argument
// is popped first.
func New[T any](items ...T) *Queue[T] {
	q := &Queue[T]{}
	q.Push(items...)
	return q
}

// Make returns an empty queue whose backing array has room for capacity
// items without reallocating.
func Make[T any](capacity int) *Queue[T] {
	return &Queue[T]{d: Deque[T]{items: make([]T, 0, capacity)}}
}

// Clone returns a copy of q with the same items. The result shares no
// backing array with q.
func (q *Queue[T]) Clone() *Queue[T] {
	return &Queue[T]{d: *q.d.Clone()}
}

// Len returns the number of items in the queue.
func (q *Queue[T]) Len() int {
	return q.d.Len()
}

// IsEmpty reports whether the queue has no items.
func (q *Queue[T]) IsEmpty() bool {
	return q.d.IsEmpty()
}

// Clear removes all items, keeping the backing array for reuse.
func (q *Queue[T]) Clear() {
	q.d.Clear()
}

// Push puts items on the back of the queue, in order.
func (q *Queue[T]) Push(items ...T) {
	q.d.PushBack(items...)
}

// Pop removes and returns the front item, and true. It returns the zero
// value and false when the queue is empty.
func (q *Queue[T]) Pop() (T, bool) {
	return q.d.PopFront()
}

// Peek returns the front item without removing it, and true. It returns the
// zero value and false when the queue is empty.
func (q *Queue[T]) Peek() (T, bool) {
	return q.d.PeekFront()
}

// MustPop removes and returns the front item. It panics if the queue is
// empty, so only use it where the invariant is already known.
func (q *Queue[T]) MustPop() T {
	return q.d.MustPopFront()
}

// MustPeek returns the front item without removing it. It panics if the
// queue is empty, so only use it where the invariant is already known.
func (q *Queue[T]) MustPeek() T {
	return q.d.MustPeekFront()
}

// Seq yields the items front-to-back, in Pop order, without consuming the
// queue. It stops early when yield returns false.
func (q *Queue[T]) Seq() iter.Seq[T] {
	return q.d.Seq()
}

// Into appends the items to dst[:0] front-to-back, in Pop order, reusing
// dst's capacity so repeated calls with a large enough buffer allocate
// nothing.
func (q *Queue[T]) Into(dst []T) []T {
	return q.d.Into(dst)
}
