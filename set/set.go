// Package set provides a generic hash set for puzzle work.
//
// It exists because the standard library has no set type; importing "set"
// does not shadow anything and keeps puzzle code reading naturally:
//
//	visited := set.New(start)
//	if visited.Has(next) { ... }
package set

import "iter"

// Set is a hash set of comparable values backed by a map.
//
// The zero value is an empty set, ready to use:
//
//	var s set.Set[int]
//	s.Add(1)
//
// Element order in Seq, Items, ItemsInto, and Pop is unspecified, like Go
// map iteration. Methods use pointer receivers; a nil *Set panics like any
// nil pointer. Set is not safe for concurrent use.
type Set[T comparable] struct {
	m map[T]struct{}
}

// New returns a set containing items. Duplicate items are ignored.
func New[T comparable](items ...T) *Set[T] {
	s := &Set[T]{m: make(map[T]struct{}, len(items))}
	for _, v := range items {
		s.m[v] = struct{}{}
	}
	return s
}

// FromSeq returns a set of every value yielded by seq, consuming it.
//
// The set grows incrementally because iter.Seq carries no count; when the
// size is known, Make plus Add allocates less.
//
//	s := set.FromSeq(g.RowSeq(3)) // distinct values in row 3
func FromSeq[T comparable](seq iter.Seq[T]) *Set[T] {
	s := &Set[T]{m: make(map[T]struct{})}
	for v := range seq {
		s.m[v] = struct{}{}
	}
	return s
}

// Make returns an empty set with room for hint elements without rehashing.
func Make[T comparable](hint int) *Set[T] {
	return &Set[T]{m: make(map[T]struct{}, hint)}
}

// Clone returns a copy of s with the same elements. The result shares no
// storage with s.
func (s *Set[T]) Clone() *Set[T] {
	c := Make[T](len(s.m))
	for v := range s.m {
		c.m[v] = struct{}{}
	}
	return c
}

// Add inserts items into s, ignoring duplicates.
func (s *Set[T]) Add(items ...T) {
	if s.m == nil {
		s.m = make(map[T]struct{})
	}
	for _, v := range items {
		s.m[v] = struct{}{}
	}
}

// Remove deletes items from s. Items not present are ignored.
func (s *Set[T]) Remove(items ...T) {
	for _, v := range items {
		delete(s.m, v)
	}
}

// Has reports whether v is in s.
func (s *Set[T]) Has(v T) bool {
	_, ok := s.m[v]
	return ok
}

// Pop removes and returns an arbitrary element of s, and true. It returns
// the zero value and false when s is empty. Which element is popped is
// unspecified.
func (s *Set[T]) Pop() (T, bool) {
	for v := range s.m {
		delete(s.m, v)
		return v, true
	}
	var zero T
	return zero, false
}

// Len returns the number of elements in s.
func (s *Set[T]) Len() int {
	return len(s.m)
}

// IsEmpty reports whether s has no elements.
func (s *Set[T]) IsEmpty() bool {
	return len(s.m) == 0
}

// Clear removes all elements, keeping the map's buckets for reuse: refilling
// a cleared set neither rehashes nor reallocates. Drop the set itself to
// release the memory. Clearing the zero value is a no-op.
func (s *Set[T]) Clear() {
	clear(s.m)
}

// Union returns a new set with the elements of s and all others. The inputs
// are not modified. Union with no arguments returns a copy of s.
//
// The result is presized to the combined input size, so merging largely
// disjoint sets never rehashes. Heavily overlapping inputs over-reserve
// instead; use UnionGrow there.
func (s *Set[T]) Union(others ...*Set[T]) *Set[T] {
	hint := len(s.m)
	for _, o := range others {
		hint += len(o.m)
	}
	res := Make[T](hint)
	for v := range s.m {
		res.m[v] = struct{}{}
	}
	for _, o := range others {
		for v := range o.m {
			res.m[v] = struct{}{}
		}
	}
	return res
}

// UnionGrow returns a new set with the elements of s and all others, like
// Union, but sized to s and grown only as items are inserted. Prefer it when
// the inputs overlap heavily and Union's combined-size reservation would go
// to waste. The inputs are not modified.
func (s *Set[T]) UnionGrow(others ...*Set[T]) *Set[T] {
	res := s.Clone()
	for _, o := range others {
		for v := range o.m {
			res.m[v] = struct{}{}
		}
	}
	return res
}

// Intersect returns a new set with the elements common to s, first, and all
// of rest. The inputs are not modified.
func (s *Set[T]) Intersect(first *Set[T], rest ...*Set[T]) *Set[T] {
	hint := min(len(s.m), len(first.m))
	for _, o := range rest {
		hint = min(hint, len(o.m))
	}
	res := Make[T](hint)
outer:
	for v := range s.m {
		if !first.Has(v) {
			continue
		}
		for _, o := range rest {
			if !o.Has(v) {
				continue outer
			}
		}
		res.m[v] = struct{}{}
	}
	return res
}

// Difference returns a new set with the elements of s that are in none of
// others. The inputs are not modified. Difference with no arguments returns
// a copy of s.
func (s *Set[T]) Difference(others ...*Set[T]) *Set[T] {
	res := Make[T](len(s.m))
outer:
	for v := range s.m {
		for _, o := range others {
			if o.Has(v) {
				continue outer
			}
		}
		res.m[v] = struct{}{}
	}
	return res
}

// SymmetricDifference returns a new set with the elements that are in
// exactly one of s and o. The inputs are not modified.
func (s *Set[T]) SymmetricDifference(o *Set[T]) *Set[T] {
	res := Make[T](len(s.m) + len(o.m))
	for v := range s.m {
		if !o.Has(v) {
			res.m[v] = struct{}{}
		}
	}
	for v := range o.m {
		if !s.Has(v) {
			res.m[v] = struct{}{}
		}
	}
	return res
}

// AddAll inserts the elements of others into s.
func (s *Set[T]) AddAll(others ...*Set[T]) {
	if s.m == nil {
		s.m = make(map[T]struct{})
	}
	for _, o := range others {
		for v := range o.m {
			s.m[v] = struct{}{}
		}
	}
}

// RemoveAll deletes the elements of others from s.
func (s *Set[T]) RemoveAll(others ...*Set[T]) {
	if s.m == nil {
		return
	}
	for _, o := range others {
		for v := range o.m {
			delete(s.m, v)
		}
	}
}

// RetainAll deletes every element of s that is not common to s, first, and
// all of rest.
func (s *Set[T]) RetainAll(first *Set[T], rest ...*Set[T]) {
	for v := range s.m {
		if !first.Has(v) {
			delete(s.m, v)
			continue
		}
		for _, o := range rest {
			if !o.Has(v) {
				delete(s.m, v)
				break
			}
		}
	}
}

// Equal reports whether s and o contain the same elements.
func (s *Set[T]) Equal(o *Set[T]) bool {
	if len(s.m) != len(o.m) {
		return false
	}
	for v := range s.m {
		if !o.Has(v) {
			return false
		}
	}
	return true
}

// IsSubset reports whether every element of s is also in o.
func (s *Set[T]) IsSubset(o *Set[T]) bool {
	if len(s.m) > len(o.m) {
		return false
	}
	for v := range s.m {
		if !o.Has(v) {
			return false
		}
	}
	return true
}

// IsSuperset reports whether every element of o is also in s.
func (s *Set[T]) IsSuperset(o *Set[T]) bool {
	return o.IsSubset(s)
}

// Overlaps reports whether s and o share at least one element, iterating the
// smaller set.
func (s *Set[T]) Overlaps(o *Set[T]) bool {
	a, b := s, o
	if len(a.m) > len(b.m) {
		a, b = b, a
	}
	for v := range a.m {
		if b.Has(v) {
			return true
		}
	}
	return false
}

// Seq yields the elements of s in unspecified order, stopping early when
// yield returns false.
func (s *Set[T]) Seq() iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range s.m {
			if !yield(v) {
				return
			}
		}
	}
}

// Items returns a newly allocated slice of s's elements in unspecified
// order.
func (s *Set[T]) Items() []T {
	return s.appendTo(make([]T, 0, len(s.m)))
}

// ItemsInto appends the elements of s to dst[:0], reusing dst's capacity so
// repeated calls with a large enough buffer allocate nothing. The order is
// unspecified.
func (s *Set[T]) ItemsInto(dst []T) []T {
	return s.appendTo(dst[:0])
}

func (s *Set[T]) appendTo(dst []T) []T {
	for v := range s.m {
		dst = append(dst, v)
	}
	return dst
}
