// Package bitset provides set operations over a word-sized bitset: a Set
// holds positions 0-63, one bit each, so set algebra becomes single machine
// instructions.
//
// The vocabulary is the same as set.Set; the hardware operations the
// methods replace are spelled out once, so nobody has to rediscover them:
//
//	set operation       bit operation       Set method
//	----------------    ----------------    ----------------------
//	singleton {n}       1 << n              New(n), Add(n)
//	union               a | b               a.Union(b)
//	intersection        a & b               a.Intersect(b)
//	difference          a &^ b              a.Difference(b)
//	symmetric diff      a ^ b               a.SymmetricDifference(b)
//	subset test         a &^ b == 0         a.IsSubset(b)
//	membership          b & (1<<n) != 0     b.Has(n)
//	cardinality         popcount            b.Len()
//
// A Set is a plain comparable value: it can be a map key, an element of
// set.Set, or a field in a graph.BFS state struct — things a hash set
// cannot do. Because it is a value, mutating methods return the updated
// Set; assign the result back:
//
//	seen := bitset.New(0, 5, 25) // 'a', 'f', 'z'
//	seen = seen.Add(3)
//	if seen.Has(5) { ... }
//
// The raw word is reachable for puzzle inputs that are literal bitmasks
// (Bits, FromBits). ShiftLeft/ShiftRight translate the whole set along the
// position axis and are the only operations here that can drop elements;
// Rotate wraps instead.
package bitset

import (
	"fmt"
	"iter"
	"math/bits"
	"strconv"
	"strings"
)

// Set is a set of integer positions 0-63 stored as one bit each in a
// single uint64.
//
// The zero value is an empty Set, ready to use, and a Set stays comparable
// and hashable no matter what it contains. Set is a value type: methods
// use value receivers and every mutating method returns the updated Set.
type Set struct {
	bits uint64
}

func check(position int) {
	if position < 0 || position > 63 {
		panic(fmt.Sprintf("bitset: position %d out of range [0, 63]", position))
	}
}

// New returns a Set containing the given positions. Duplicates are ignored.
// Positions must be in [0, 63].
func New(positions ...int) Set {
	var s Set
	for _, p := range positions {
		check(p)
		s.bits |= 1 << uint(p)
	}
	return s
}

// FromSeq returns a Set of every position yielded by seq, consuming it.
// Positions must be in [0, 63].
func FromSeq(seq iter.Seq[int]) Set {
	var s Set
	for p := range seq {
		s = s.Add(p)
	}
	return s
}

// Bits returns the raw underlying word: bit n set means position n present.
// This is the escape hatch for puzzle inputs that are literal bitmasks and
// for operations this package does not cover.
func (s Set) Bits() uint64 {
	return s.bits
}

// FromBits returns a Set from a raw word: bit n set means position n
// present.
func FromBits(word uint64) Set {
	return Set{bits: word}
}

// Range returns a Set containing every position from lo through hi,
// inclusive. Bounds must be within [0, 63]; a reversed range panics.
func Range(lo, hi int) Set {
	if lo > hi {
		panic(fmt.Sprintf("bitset: reversed range [%d, %d]", lo, hi))
	}
	check(lo)
	check(hi)
	var s Set
	for p := lo; p <= hi; p++ {
		s.bits |= 1 << uint(p)
	}
	return s
}

// Add returns a copy of s with the given positions added. Duplicates and
// positions already present are ignored. Positions must be in [0, 63].
func (s Set) Add(positions ...int) Set {
	for _, p := range positions {
		check(p)
		s.bits |= 1 << uint(p)
	}
	return s
}

// Remove returns a copy of s with the given positions deleted. Positions
// not present are ignored. Positions must be in [0, 63].
func (s Set) Remove(positions ...int) Set {
	for _, p := range positions {
		check(p)
		s.bits &^= 1 << uint(p)
	}
	return s
}

// Has reports whether position is in s. Positions must be in [0, 63].
func (s Set) Has(position int) bool {
	check(position)
	return s.bits&(1<<uint(position)) != 0
}

// Len returns the number of positions in s.
func (s Set) Len() int {
	return bits.OnesCount64(s.bits)
}

// IsEmpty reports whether s has no positions.
func (s Set) IsEmpty() bool {
	return s.bits == 0
}

// Clear returns an empty Set. As a value type there is no shared storage to
// retain or release.
func (s Set) Clear() Set {
	return Set{}
}

// Union returns a Set with the positions of s and all others — the bitwise
// OR. Union with no arguments returns s unchanged.
func (s Set) Union(others ...Set) Set {
	for _, o := range others {
		s.bits |= o.bits
	}
	return s
}

// Intersect returns a Set with the positions common to s, first, and all
// of rest — the bitwise AND.
func (s Set) Intersect(first Set, rest ...Set) Set {
	s.bits &= first.bits
	for _, o := range rest {
		s.bits &= o.bits
	}
	return s
}

// Difference returns a Set with the positions of s that are in none of
// others — the bitwise AND NOT. Difference with no arguments returns s
// unchanged.
func (s Set) Difference(others ...Set) Set {
	for _, o := range others {
		s.bits &^= o.bits
	}
	return s
}

// SymmetricDifference returns a Set with the positions that are in exactly
// one of s and o — the bitwise XOR.
func (s Set) SymmetricDifference(o Set) Set {
	s.bits ^= o.bits
	return s
}

// Equal reports whether s and o contain the same positions.
func (s Set) Equal(o Set) bool {
	return s.bits == o.bits
}

// IsSubset reports whether every position of s is also in o.
func (s Set) IsSubset(o Set) bool {
	return s.bits&^o.bits == 0
}

// IsSuperset reports whether every position of o is also in s.
func (s Set) IsSuperset(o Set) bool {
	return o.IsSubset(s)
}

// Overlaps reports whether s and o share at least one position.
func (s Set) Overlaps(o Set) bool {
	return s.bits&o.bits != 0
}

// Disjoint reports whether s and o share no positions — the readable
// negation of Overlaps.
func (s Set) Disjoint(o Set) bool {
	return s.bits&o.bits == 0
}

// HasAll reports whether every listed position is in s. Duplicates are
// fine; an empty list is vacuously true. Positions must be in [0, 63].
func (s Set) HasAll(positions ...int) bool {
	for _, p := range positions {
		if !s.Has(p) {
			return false
		}
	}
	return true
}

// HasAny reports whether at least one listed position is in s. An empty
// list yields false. Positions must be in [0, 63].
func (s Set) HasAny(positions ...int) bool {
	for _, p := range positions {
		if s.Has(p) {
			return true
		}
	}
	return false
}

// IsProperSubset reports whether every position of s is also in o and the
// two sets are not equal.
func (s Set) IsProperSubset(o Set) bool {
	return s.IsSubset(o) && s.bits != o.bits
}

// IsProperSuperset reports whether every position of o is also in s and
// the two sets are not equal.
func (s Set) IsProperSuperset(o Set) bool {
	return o.IsProperSubset(s)
}

// ShiftLeft returns a Set with every position moved up by n: position p
// becomes p+n. Positions pushed past 63 are dropped — this is the one
// operation here that loses elements — and n must be in [0, 63], since a
// larger count would silently empty the set. Rotate never loses elements.
func (s Set) ShiftLeft(n int) Set {
	check(n)
	return Set{bits: s.bits << uint(n)}
}

// ShiftRight returns a Set with every position moved down by n: position p
// becomes p-n. Positions below n are dropped; n must be in [0, 63], since a
// larger count would silently empty the set. Rotate never loses elements.
func (s Set) ShiftRight(n int) Set {
	check(n)
	return Set{bits: s.bits >> uint(n)}
}

// Rotate returns a Set with every position moved by n modulo 64: position p
// becomes (p+n) mod 64, so no elements are ever lost. Positive n moves up,
// negative n moves down; any n is valid.
func (s Set) Rotate(n int) Set {
	r := uint(((n % 64) + 64) % 64)
	return Set{bits: s.bits<<r | s.bits>>(64-r)}
}

// Min returns the smallest position in s.
func (s Set) Min() (int, bool) {
	if s.IsEmpty() {
		return 0, false
	}
	return bits.TrailingZeros64(s.bits), true
}

// Max returns the largest position in s.
func (s Set) Max() (int, bool) {
	if s.IsEmpty() {
		return 0, false
	}
	return 63 - bits.LeadingZeros64(s.bits), true
}

// Seq yields the positions of s in ascending order, stopping early when
// yield returns false.
func (s Set) Seq() iter.Seq[int] {
	return func(yield func(int) bool) {
		for b := s.bits; b != 0; {
			p := bits.TrailingZeros64(b)
			if !yield(p) {
				return
			}
			b &= b - 1
		}
	}
}

// Positions returns a newly allocated slice of s's positions in ascending
// order.
func (s Set) Positions() []int {
	out := make([]int, 0, s.Len())
	for p := range s.Seq() {
		out = append(out, p)
	}
	return out
}

// String renders s as a brace-list of ascending positions, like "{2,5,9}";
// an empty Set renders as "∅".
func (s Set) String() string {
	if s.IsEmpty() {
		return "∅"
	}
	var b strings.Builder
	b.WriteByte('{')
	for i, p := range s.Positions() {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Itoa(p))
	}
	b.WriteByte('}')
	return b.String()
}
