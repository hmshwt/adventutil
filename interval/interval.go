// Package interval provides integer range algebra: sets of values stored as
// spans you can union, intersect, cut, and measure without enumerating
// members. A pool of a million values is a handful of spans:
//
//	seats := interval.New(
//		interval.Span[int]{100, 250},
//		interval.Span[int]{260, 400},
//	)
//	free := seats.Difference(interval.New(interval.Span[int]{150, 180}))
//	if free.Contains(200) { ... }
//	n := seats.Len() // 292, no enumeration
//
// Spans are closed (both endpoints inclusive) so puzzle ranges translate
// directly, with no +1/-1 bookkeeping at the boundaries. Mapping a span
// through a puzzle rule (the 2023 day 5 shape) composes from Overlap and
// Cut; the library never needs to know what the values mean.
package interval

import (
	"cmp"
	"fmt"
	"iter"
	"slices"
	"strings"
)

// Integer constrains Ranges and Span to integer element types. Adjacency
// merging needs +1, which only integers provide, and keeps the canonical
// form of Ranges exact.
type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// Span is one closed range [Lo, Hi], both endpoints inclusive. A span with
// Lo > Hi is empty; the zero Span is the single point 0, so a missing span
// is always reported by a separate bool, never by a zero Span.
type Span[T Integer] struct {
	Lo, Hi T
}

// Empty reports whether s covers no values (Lo > Hi).
func (s Span[T]) Empty() bool { return s.Lo > s.Hi }

// Contains reports whether v is inside s.
func (s Span[T]) Contains(v T) bool { return s.Lo <= v && v <= s.Hi }

// Len returns the number of values s covers, Hi-Lo+1 computed in uint64
// space so spans reaching below zero count correctly. An empty span covers
// nothing and returns 0. A span covering the entire uint64 domain would
// count 2^64, which wraps to 0.
func (s Span[T]) Len() uint64 {
	if s.Empty() {
		return 0
	}
	return uint64(s.Hi) - uint64(s.Lo) + 1
}

// Overlap returns the intersection of a and b, and whether they overlap.
// On miss the returned span is meaningless.
func Overlap[T Integer](a, b Span[T]) (Span[T], bool) {
	lo := max(a.Lo, b.Lo)
	hi := min(a.Hi, b.Hi)
	if lo > hi {
		return Span[T]{}, false
	}
	return Span[T]{lo, hi}, true
}

// Cut returns the pieces of s left after removing by: zero pieces when by
// covers s, one when by misses or cuts an end, two when it splits the
// middle. An empty by removes nothing and yields s as the single piece.
// Pieces are in order and never adjacent.
func Cut[T Integer](s, by Span[T]) []Span[T] {
	if s.Empty() {
		return nil
	}
	if by.Empty() {
		return []Span[T]{s}
	}
	out := make([]Span[T], 0, 2)
	if s.Lo < by.Lo {
		out = append(out, Span[T]{s.Lo, min(by.Lo-1, s.Hi)})
	}
	if by.Hi < s.Hi {
		out = append(out, Span[T]{by.Hi + 1, s.Hi})
	}
	return out
}

// adjacent reports whether hi+1 == lo, wrap-safe at the type maximum: when
// hi is the largest value of its type, hi+1 wraps below hi and nothing can
// be adjacent to it.
func adjacent[T Integer](hi, lo T) bool {
	n := hi + 1
	return n > hi && n == lo
}

// reaches reports whether a span ending at end overlaps or touches a span
// starting at start.
func reaches[T Integer](end, start T) bool {
	return end >= start || adjacent(end, start)
}

// Ranges is a set of integer values stored as disjoint spans, so algebra,
// membership, and counting run on the span list, never on the members.
//
// The stored form is canonical: spans are sorted by Lo, never empty,
// pairwise disjoint, and non-adjacent ([1,3] and [4,6] merge to [1,6]),
// which makes Equal a plain comparison and binary searches valid on both
// endpoints. The zero value is an empty Ranges, ready to use. Methods use
// pointer receivers; Ranges is not safe for concurrent use.
type Ranges[T Integer] struct {
	spans []Span[T]
}

// New returns a Ranges covering every value of the given spans. Empty spans
// are ignored; overlapping and adjacent spans merge.
func New[T Integer](spans ...Span[T]) *Ranges[T] {
	r := Make[T](len(spans))
	r.spans = append(r.spans, spans...)
	r.spans = normalize(r.spans)
	return r
}

// Single returns a Ranges covering one span. An empty span yields empty
// Ranges.
func Single[T Integer](lo, hi T) *Ranges[T] {
	if lo > hi {
		return &Ranges[T]{}
	}
	return &Ranges[T]{spans: []Span[T]{{lo, hi}}}
}

// FromSpans returns a Ranges of every span yielded by seq, consuming it.
func FromSpans[T Integer](seq iter.Seq[Span[T]]) *Ranges[T] {
	r := Make[T](0)
	for s := range seq {
		if !s.Empty() {
			r.spans = append(r.spans, s)
		}
	}
	r.spans = normalize(r.spans)
	return r
}

// Make returns an empty Ranges with room for hint spans without growing.
func Make[T Integer](hint int) *Ranges[T] {
	return &Ranges[T]{spans: make([]Span[T], 0, hint)}
}

// Clone returns a copy of r with the same coverage. The result shares no
// storage with r.
func (r *Ranges[T]) Clone() *Ranges[T] {
	c := Make[T](len(r.spans))
	c.spans = append(c.spans, r.spans...)
	return c
}

// normalize sorts, drops empty spans, and merges overlapping and adjacent
// spans in place, returning the compacted prefix.
func normalize[T Integer](spans []Span[T]) []Span[T] {
	spans = slices.DeleteFunc(spans, func(s Span[T]) bool { return s.Empty() })
	byLo := func(a, b Span[T]) int { return cmp.Compare(a.Lo, b.Lo) }
	if !slices.IsSortedFunc(spans, byLo) {
		slices.SortFunc(spans, byLo)
	}
	out := spans[:0]
	for _, s := range spans {
		if n := len(out); n > 0 {
			last := &out[n-1]
			if s.Lo <= last.Hi || adjacent(last.Hi, s.Lo) {
				if s.Hi > last.Hi {
					last.Hi = s.Hi
				}
				continue
			}
		}
		out = append(out, s)
	}
	return out
}

// IsEmpty reports whether r covers no values.
func (r *Ranges[T]) IsEmpty() bool { return len(r.spans) == 0 }

// Len returns the number of values r covers, without enumerating them.
func (r *Ranges[T]) Len() uint64 {
	var n uint64
	for _, s := range r.spans {
		n += s.Len()
	}
	return n
}

// Min returns the smallest value r covers.
func (r *Ranges[T]) Min() (T, bool) {
	var zero T
	if len(r.spans) == 0 {
		return zero, false
	}
	return r.spans[0].Lo, true
}

// Max returns the largest value r covers.
func (r *Ranges[T]) Max() (T, bool) {
	var zero T
	if len(r.spans) == 0 {
		return zero, false
	}
	return r.spans[len(r.spans)-1].Hi, true
}

// Contains reports whether v is in r, by binary search.
func (r *Ranges[T]) Contains(v T) bool {
	pos, found := slices.BinarySearchFunc(r.spans, v, func(a Span[T], val T) int {
		return cmp.Compare(a.Lo, val)
	})
	if found {
		return true
	}
	return pos > 0 && v <= r.spans[pos-1].Hi
}

// ContainsSpan reports whether every value of s is in r. An empty span is
// vacuously contained.
func (r *Ranges[T]) ContainsSpan(s Span[T]) bool {
	if s.Empty() {
		return true
	}
	pos, found := slices.BinarySearchFunc(r.spans, s.Lo, func(a Span[T], val T) int {
		return cmp.Compare(a.Lo, val)
	})
	if !found {
		pos--
	}
	return pos >= 0 && s.Hi <= r.spans[pos].Hi
}

// OverlapsSpan reports whether r and s share at least one value.
func (r *Ranges[T]) OverlapsSpan(s Span[T]) bool {
	if s.Empty() {
		return false
	}
	pos, _ := slices.BinarySearchFunc(r.spans, s.Lo, func(a Span[T], val T) int {
		return cmp.Compare(a.Hi, val)
	})
	return pos < len(r.spans) && r.spans[pos].Lo <= s.Hi
}

// Add inserts spans into r. Empty spans are ignored; overlapping and
// adjacent spans merge.
func (r *Ranges[T]) Add(spans ...Span[T]) {
	for _, s := range spans {
		if !s.Empty() {
			r.addOne(s)
		}
	}
}

// AddPoint inserts the single value v.
func (r *Ranges[T]) AddPoint(v T) { r.Add(Span[T]{v, v}) }

// addOne merges s into the canonical span list with a local insert: the
// neighbors that reach s are absorbed, the middle is shifted in place, and
// nothing beyond the merge window is touched.
func (r *Ranges[T]) addOne(s Span[T]) {
	sp := r.spans
	at, _ := slices.BinarySearchFunc(sp, s.Lo, func(a Span[T], val T) int {
		return cmp.Compare(a.Lo, val)
	})
	lo, hi := s.Lo, s.Hi
	from := at
	for from > 0 && reaches(sp[from-1].Hi, lo) {
		if sp[from-1].Lo < lo {
			lo = sp[from-1].Lo
		}
		if sp[from-1].Hi > hi {
			hi = sp[from-1].Hi
		}
		from--
	}
	to := at
	for to < len(sp) && reaches(hi, sp[to].Lo) {
		if sp[to].Hi > hi {
			hi = sp[to].Hi
		}
		to++
	}
	merged := Span[T]{lo, hi}
	if from == to {
		r.spans = append(sp, Span[T]{})
		copy(r.spans[from+1:], sp[from:])
		r.spans[from] = merged
		return
	}
	r.spans = append(sp[:from], merged)
	r.spans = append(r.spans, sp[to:]...)
}

// Remove deletes spans from r. Empty spans are ignored; values not present
// are ignored.
func (r *Ranges[T]) Remove(spans ...Span[T]) {
	for _, s := range spans {
		r.removeOne(s)
	}
}

// removeOne cuts one span out of the canonical list in place.
func (r *Ranges[T]) removeOne(s Span[T]) {
	if s.Empty() {
		return
	}
	sp := r.spans
	start, _ := slices.BinarySearchFunc(sp, s.Lo, func(a Span[T], val T) int {
		return cmp.Compare(a.Hi, val)
	})
	if start == len(sp) {
		return
	}
	end, found := slices.BinarySearchFunc(sp, s.Hi, func(a Span[T], val T) int {
		return cmp.Compare(a.Lo, val)
	})
	if found {
		end++
	}
	if end == start {
		return
	}
	first, last := sp[start], sp[end-1]
	hasL := first.Lo < s.Lo
	hasR := last.Hi > s.Hi
	np := 0
	if hasL {
		np++
	}
	if hasR {
		np++
	}
	total := start + np + (len(sp) - end)
	if total > len(sp) {
		sp = append(sp, make([]Span[T], total-len(sp))...)
	}
	m := copy(sp[start+np:], sp[end:])
	if hasL {
		sp[start] = Span[T]{first.Lo, s.Lo - 1}
	}
	if hasR {
		if hasL {
			sp[start+1] = Span[T]{s.Hi + 1, last.Hi}
		} else {
			sp[start] = Span[T]{s.Hi + 1, last.Hi}
		}
	}
	r.spans = sp[:start+np+m]
}

// Union returns a new Ranges covering every value in r and all others. The
// inputs are not modified. Union with no arguments returns a copy of r.
//
// Operands merge pairwise by linear sweep, so canonical (sorted) inputs
// cost O(n+m) each, never a sort.
func (r *Ranges[T]) Union(others ...*Ranges[T]) *Ranges[T] {
	res := r.Clone()
	for _, o := range others {
		res = res.mergeOne(o)
	}
	return res
}

// mergeOne merges two canonical lists with a two-pointer sweep, absorbing
// every span that overlaps or touches the current output span.
func (r *Ranges[T]) mergeOne(o *Ranges[T]) *Ranges[T] {
	res := Make[T](len(r.spans) + len(o.spans))
	absorb := func(cur Span[T], spans []Span[T], at int) (Span[T], int) {
		for at < len(spans) && reaches(cur.Hi, spans[at].Lo) {
			if spans[at].Hi > cur.Hi {
				cur.Hi = spans[at].Hi
			}
			at++
		}
		return cur, at
	}
	i, j := 0, 0
	for i < len(r.spans) && j < len(o.spans) {
		var cur Span[T]
		if r.spans[i].Lo <= o.spans[j].Lo {
			cur = r.spans[i]
			i++
		} else {
			cur = o.spans[j]
			j++
		}
		cur, i = absorb(cur, r.spans, i)
		cur, j = absorb(cur, o.spans, j)
		if n := len(res.spans); n > 0 && reaches(res.spans[n-1].Hi, cur.Lo) {
			if cur.Hi > res.spans[n-1].Hi {
				res.spans[n-1].Hi = cur.Hi
			}
		} else {
			res.spans = append(res.spans, cur)
		}
	}
	tail := func(spans []Span[T]) {
		for _, s := range spans {
			if n := len(res.spans); n > 0 && reaches(res.spans[n-1].Hi, s.Lo) {
				if s.Hi > res.spans[n-1].Hi {
					res.spans[n-1].Hi = s.Hi
				}
				continue
			}
			res.spans = append(res.spans, s)
		}
	}
	tail(r.spans[i:])
	tail(o.spans[j:])
	return res
}

// Intersect returns a new Ranges covering the values common to r, first,
// and all of rest. The inputs are not modified.
func (r *Ranges[T]) Intersect(first *Ranges[T], rest ...*Ranges[T]) *Ranges[T] {
	res := r.intersectOne(first)
	for _, o := range rest {
		res = res.intersectOne(o)
	}
	return res
}

// intersectOne sweeps two canonical lists; output spans never overlap, and
// the one case that can produce adjacent spans (two inputs meeting at a
// boundary) is merged inline.
func (r *Ranges[T]) intersectOne(o *Ranges[T]) *Ranges[T] {
	res := Make[T](min(len(r.spans), len(o.spans)))
	i, j := 0, 0
	for i < len(r.spans) && j < len(o.spans) {
		sa, sb := r.spans[i], o.spans[j]
		if hit, ok := Overlap(sa, sb); ok {
			if n := len(res.spans); n > 0 && adjacent(res.spans[n-1].Hi, hit.Lo) {
				if hit.Hi > res.spans[n-1].Hi {
					res.spans[n-1].Hi = hit.Hi
				}
			} else {
				res.spans = append(res.spans, hit)
			}
		}
		if sa.Hi < sb.Hi {
			i++
		} else if sb.Hi < sa.Hi {
			j++
		} else {
			i++
			j++
		}
	}
	return res
}

// Difference returns a new Ranges with the values of r that are in none of
// others. The inputs are not modified. Difference with no arguments returns
// a copy of r.
func (r *Ranges[T]) Difference(others ...*Ranges[T]) *Ranges[T] {
	res := r.Clone()
	for _, o := range others {
		res = res.differenceOne(o)
	}
	return res
}

// differenceOne sweeps r minus one operand; each operand span cuts the
// current piece into at most a left piece and a remainder, so the output is
// canonical by construction.
func (r *Ranges[T]) differenceOne(o *Ranges[T]) *Ranges[T] {
	res := Make[T](len(r.spans) + len(o.spans))
	j := 0
	for _, sa := range r.spans {
		cur := sa
		consumed := false
		for j < len(o.spans) {
			sb := o.spans[j]
			if sb.Hi < cur.Lo {
				j++
				continue
			}
			if sb.Lo > cur.Hi {
				break
			}
			if cur.Lo < sb.Lo {
				res.spans = append(res.spans, Span[T]{cur.Lo, sb.Lo - 1})
			}
			if sb.Hi >= cur.Hi {
				consumed = true
				break
			}
			cur.Lo = sb.Hi + 1
		}
		if !consumed {
			res.spans = append(res.spans, cur)
		}
	}
	return res
}

// SymmetricDifference returns a new Ranges with the values that are in
// exactly one of r and o. The inputs are not modified.
func (r *Ranges[T]) SymmetricDifference(o *Ranges[T]) *Ranges[T] {
	return r.Difference(o).Union(o.Difference(r))
}

// AddAll inserts the ranges of others into r.
func (r *Ranges[T]) AddAll(others ...*Ranges[T]) {
	hint := len(r.spans)
	for _, o := range others {
		hint += len(o.spans)
	}
	all := make([]Span[T], 0, hint)
	all = append(all, r.spans...)
	for _, o := range others {
		all = append(all, o.spans...)
	}
	r.spans = normalize(all)
}

// RemoveAll deletes the ranges of others from r.
func (r *Ranges[T]) RemoveAll(others ...*Ranges[T]) {
	r.spans = r.Difference(others...).spans
}

// RetainAll deletes every value of r that is not common to r, first, and
// all of rest.
func (r *Ranges[T]) RetainAll(first *Ranges[T], rest ...*Ranges[T]) {
	r.spans = r.Intersect(first, rest...).spans
}

// Equal reports whether r and o cover the same values. Both are canonical,
// so this is a plain span-list comparison.
func (r *Ranges[T]) Equal(o *Ranges[T]) bool {
	return slices.Equal(r.spans, o.spans)
}

// IsSubset reports whether every value of r is also in o.
func (r *Ranges[T]) IsSubset(o *Ranges[T]) bool {
	j := 0
	for _, sa := range r.spans {
		for j < len(o.spans) && o.spans[j].Hi < sa.Lo {
			j++
		}
		if j == len(o.spans) || o.spans[j].Lo > sa.Lo || sa.Hi > o.spans[j].Hi {
			return false
		}
	}
	return true
}

// IsSuperset reports whether every value of o is also in r.
func (r *Ranges[T]) IsSuperset(o *Ranges[T]) bool { return o.IsSubset(r) }

// Overlaps reports whether r and o share at least one value.
func (r *Ranges[T]) Overlaps(o *Ranges[T]) bool {
	i, j := 0, 0
	for i < len(r.spans) && j < len(o.spans) {
		if _, ok := Overlap(r.spans[i], o.spans[j]); ok {
			return true
		}
		if r.spans[i].Hi < o.spans[j].Hi {
			i++
		} else {
			j++
		}
	}
	return false
}

// Clear removes all coverage, keeping the span slice's capacity for reuse:
// refilling a cleared Ranges neither re-allocates nor re-sorts. Drop the
// Ranges itself to release the memory. Clearing the zero value is a no-op.
func (r *Ranges[T]) Clear() {
	clear(r.spans)
	r.spans = r.spans[:0]
}

// Seq yields the spans of r in ascending order, stopping early when yield
// returns false.
func (r *Ranges[T]) Seq() iter.Seq[Span[T]] {
	return func(yield func(Span[T]) bool) {
		for _, s := range r.spans {
			if !yield(s) {
				return
			}
		}
	}
}

// Spans returns a newly allocated copy of r's spans in ascending order.
func (r *Ranges[T]) Spans() []Span[T] {
	out := make([]Span[T], len(r.spans))
	copy(out, r.spans)
	return out
}

// String renders r as space-separated closed spans, like "[1-3] [7-9]";
// empty Ranges renders as "∅".
func (r *Ranges[T]) String() string {
	if len(r.spans) == 0 {
		return "∅"
	}
	var b strings.Builder
	for i, s := range r.spans {
		if i > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "[%v-%v]", s.Lo, s.Hi)
	}
	return b.String()
}
