// Package stack provides a generic LIFO stack for puzzle work.
//
// It exists because the standard library has no stack type; importing
// "stack" does not shadow anything and keeps puzzle code reading naturally:
//
//	var frontier stack.Stack[grid.Point]
//	frontier.Push(start)
package stack

import "iter"

// Stack is a LIFO stack backed by a slice.
//
// The zero value is an empty stack, ready to use:
//
//	var s stack.Stack[string]
//	s.Push("a")
//
// The canonical item order is top-to-bottom (pop order): Seq and Into yield
// in that order without consuming the stack, and New pushes its arguments
// bottom-to-top so Peek returns the last argument. Methods use pointer
// receivers; a nil *Stack panics like any nil pointer. Stack is not safe for
// concurrent use.
type Stack[T any] struct {
	items []T
}

// New returns a stack with items pushed bottom-to-top, so the last argument
// ends up on top.
func New[T any](items ...T) *Stack[T] {
	s := &Stack[T]{}
	s.Push(items...)
	return s
}

// Make returns an empty stack whose backing array has room for capacity
// items without reallocating.
func Make[T any](capacity int) *Stack[T] {
	return &Stack[T]{items: make([]T, 0, capacity)}
}

// Clone returns a copy of s with the same items. The result shares no
// backing array with s.
func (s *Stack[T]) Clone() *Stack[T] {
	items := make([]T, len(s.items))
	copy(items, s.items)
	return &Stack[T]{items: items}
}

// Len returns the number of items on the stack.
func (s *Stack[T]) Len() int {
	return len(s.items)
}

// IsEmpty reports whether the stack has no items.
func (s *Stack[T]) IsEmpty() bool {
	return len(s.items) == 0
}

// Push puts items on the stack in order, so the last item is on top.
func (s *Stack[T]) Push(items ...T) {
	s.items = append(s.items, items...)
}

// Pop removes and returns the top item, and true. It returns the zero value
// and false when the stack is empty. The popped slot is zeroed so large
// stacks do not pin references.
func (s *Stack[T]) Pop() (T, bool) {
	n := len(s.items)
	if n == 0 {
		var zero T
		return zero, false
	}
	v := s.items[n-1]
	var zero T
	s.items[n-1] = zero
	s.items = s.items[:n-1]
	return v, true
}

// MustPop removes and returns the top item. It panics if the stack is empty,
// so only use it where the invariant is already known.
func (s *Stack[T]) MustPop() T {
	v, ok := s.Pop()
	if !ok {
		panic("stack.MustPop: stack is empty")
	}
	return v
}

// Peek returns the top item without removing it, and true. It returns the
// zero value and false when the stack is empty.
func (s *Stack[T]) Peek() (T, bool) {
	n := len(s.items)
	if n == 0 {
		var zero T
		return zero, false
	}
	return s.items[n-1], true
}

// MustPeek returns the top item without removing it. It panics if the stack
// is empty, so only use it where the invariant is already known.
func (s *Stack[T]) MustPeek() T {
	v, ok := s.Peek()
	if !ok {
		panic("stack.MustPeek: stack is empty")
	}
	return v
}

// Clear removes all items, zeroing them and keeping the backing array for
// reuse: refilling a cleared stack stays allocation-free. Drop the stack
// itself to release the memory.
func (s *Stack[T]) Clear() {
	clear(s.items)
	s.items = s.items[:0]
}

// Seq yields the items from top to bottom, in pop order, without consuming
// the stack. It stops early when yield returns false.
func (s *Stack[T]) Seq() iter.Seq[T] {
	return func(yield func(T) bool) {
		for i := len(s.items) - 1; i >= 0; i-- {
			if !yield(s.items[i]) {
				return
			}
		}
	}
}

// Into appends the items to dst[:0] from top to bottom, in pop order,
// reusing dst's capacity so repeated calls with a large enough buffer
// allocate nothing.
func (s *Stack[T]) Into(dst []T) []T {
	dst = dst[:0]
	for i := len(s.items) - 1; i >= 0; i-- {
		dst = append(dst, s.items[i])
	}
	return dst
}
