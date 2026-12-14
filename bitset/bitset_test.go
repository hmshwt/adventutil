package bitset_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	"go.krafteer.com/adventutil/bitset"
	"go.krafteer.com/adventutil/internal/testutil"
	"go.krafteer.com/adventutil/set"
)

func TestNewAndBasics(t *testing.T) {
	s := bitset.New(5, 2, 25, 2)
	if !s.Has(2) || !s.Has(5) || !s.Has(25) || s.Has(3) {
		t.Fatal("unexpected New/Has results")
	}
	if got := s.Len(); got != 3 {
		t.Fatalf("expected Len 3 (duplicates ignored), got %d", got)
	}

	s = s.Add(3, 4)
	s = s.Remove(5, 50)
	if s.Has(5) || s.Has(50) || !s.Has(3) || !s.Has(4) {
		t.Fatal("unexpected Add/Remove results")
	}

	if lo, ok := s.Min(); !ok || lo != 2 {
		t.Fatalf("expected Min 2, got %d ok=%v", lo, ok)
	}
	if hi, ok := s.Max(); !ok || hi != 25 {
		t.Fatalf("expected Max 25, got %d ok=%v", hi, ok)
	}

	s = s.Clear()
	if !s.IsEmpty() || s.Len() != 0 {
		t.Fatal("expected Clear to empty")
	}
	if _, ok := s.Min(); ok {
		t.Fatal("expected Min on empty to fail")
	}
	if _, ok := s.Max(); ok {
		t.Fatal("expected Max on empty to fail")
	}
}

func TestZeroValueUsable(t *testing.T) {
	var s bitset.Set
	if !s.IsEmpty() || s.Len() != 0 || s.Has(0) {
		t.Fatal("expected zero value to behave as empty set")
	}
	s = s.Add(7)
	if !s.Has(7) || s.Len() != 1 {
		t.Fatal("expected Add on zero value to work")
	}
}

func TestPanicOnOutOfRange(t *testing.T) {
	for _, p := range []int{-1, 64, 100} {
		testutil.MustPanic(t, "New", func() { bitset.New(p) })
		testutil.MustPanic(t, "Add", func() { bitset.New(1).Add(p) })
		testutil.MustPanic(t, "Remove", func() { bitset.New(1).Remove(p) })
		testutil.MustPanic(t, "Has", func() { bitset.New(1).Has(p) })
	}
	testutil.MustPanic(t, "FromSeq", func() {
		bitset.FromSeq(slices.Values([]int{1, 64}))
	})
}

func TestBoundaries(t *testing.T) {
	s := bitset.New(0, 63)
	if !s.Has(0) || !s.Has(63) || s.Len() != 2 {
		t.Fatal("expected boundary positions 0 and 63")
	}
	if lo, _ := s.Min(); lo != 0 {
		t.Fatalf("expected Min 0, got %d", lo)
	}
	if hi, _ := s.Max(); hi != 63 {
		t.Fatalf("expected Max 63, got %d", hi)
	}
}

func TestAlgebra(t *testing.T) {
	a := bitset.New(1, 3, 5)
	b := bitset.New(3, 5, 7)

	if got := a.Union(b); !got.Equal(bitset.New(1, 3, 5, 7)) {
		t.Fatalf("expected Union to be OR: %v", got)
	}
	if got := a.Intersect(b); !got.Equal(bitset.New(3, 5)) {
		t.Fatalf("expected Intersect to be AND: %v", got)
	}
	if got := a.Difference(b); !got.Equal(bitset.New(1)) {
		t.Fatalf("expected Difference to be AND NOT: %v", got)
	}
	if got := a.SymmetricDifference(b); !got.Equal(bitset.New(1, 7)) {
		t.Fatalf("expected SymmetricDifference to be XOR: %v", got)
	}
	if got := a.Intersect(bitset.New(3, 5), bitset.New(3)); !got.Equal(bitset.New(3)) {
		t.Fatalf("expected chained Intersect {3}, got %v", got)
	}
	if got := a.Union(); !got.Equal(a) {
		t.Fatal("expected Union with no arguments to be identity")
	}
	if got := a.Difference(); !got.Equal(a) {
		t.Fatal("expected Difference with no arguments to be identity")
	}

	if !a.Intersect(b).Overlaps(b) || a.Difference(b).Overlaps(b) {
		t.Fatal("unexpected Overlaps results")
	}
	if !bitset.New(1, 3).IsSubset(a) || a.IsSubset(bitset.New(1, 3)) {
		t.Fatal("unexpected IsSubset results")
	}
	if !a.IsSuperset(bitset.New(1)) || bitset.New(1).IsSuperset(a) {
		t.Fatal("unexpected IsSuperset results")
	}
}

func TestConvenience(t *testing.T) {
	a := bitset.New(1, 3, 5)
	b := bitset.New(3, 5, 7)
	d := bitset.New(10, 20)

	if !a.Disjoint(d) || a.Disjoint(b) || !b.Disjoint(d) {
		t.Fatal("unexpected Disjoint results")
	}
	if !a.HasAll(1, 3, 5) || a.HasAll(1, 9) || !a.HasAll() {
		t.Fatal("unexpected HasAll results")
	}
	if !a.HasAny(9, 5) || a.HasAny(9, 8) || a.HasAny() {
		t.Fatal("unexpected HasAny results")
	}
	if !a.IsProperSubset(bitset.New(1, 3, 5, 7)) {
		t.Fatal("expected {1,3,5} to be a proper subset of {1,3,5,7}")
	}
	if a.IsProperSubset(a) || a.IsProperSubset(b) {
		t.Fatal("unexpected IsProperSubset results")
	}
	if !a.IsProperSuperset(bitset.New(1, 3)) || a.IsProperSuperset(a) {
		t.Fatal("unexpected IsProperSuperset results")
	}
}

func TestRange(t *testing.T) {
	if !bitset.Range(3, 5).Equal(bitset.New(3, 4, 5)) {
		t.Fatalf("expected Range(3,5) = {3,4,5}, got %v", bitset.Range(3, 5))
	}
	if !bitset.Range(4, 4).Equal(bitset.New(4)) {
		t.Fatal("expected single-point Range")
	}
	full := bitset.Range(0, 63)
	if full.Len() != 64 || !full.Has(0) || !full.Has(63) {
		t.Fatal("expected full-domain Range")
	}
	for _, r := range [][2]int{{5, 4}, {-1, 3}, {0, 64}} {
		lo, hi := r[0], r[1]
		testutil.MustPanic(t, "Range", func() { bitset.Range(lo, hi) })
	}
}

func TestBitsRoundTrip(t *testing.T) {
	m := bitset.FromBits(0b1010)
	if !m.Equal(bitset.New(1, 3)) || m.Bits() != 0b1010 {
		t.Fatalf("expected FromBits {1,3} round trip, got %v", m)
	}
	if !bitset.FromBits(0).IsEmpty() {
		t.Fatal("expected FromBits(0) to be empty")
	}
	if got := bitset.New(0, 63).Bits(); got != 1|1<<63 {
		t.Fatalf("expected boundary word, got %#x", got)
	}
}

func TestShiftAndRotate(t *testing.T) {
	m := bitset.New(1, 3)
	if !m.ShiftLeft(2).Equal(bitset.New(3, 5)) {
		t.Fatalf("expected ShiftLeft(2) = {3,5}, got %v", m.ShiftLeft(2))
	}
	if !m.ShiftRight(1).Equal(bitset.New(0, 2)) {
		t.Fatalf("expected ShiftRight(1) = {0,2}, got %v", m.ShiftRight(1))
	}
	if !bitset.New(63).ShiftLeft(1).IsEmpty() {
		t.Fatal("expected top bit to drop off")
	}
	if !bitset.New(0).ShiftRight(1).IsEmpty() {
		t.Fatal("expected bottom bit to drop off")
	}
	for _, n := range []int{-1, 64} {
		testutil.MustPanic(t, "ShiftLeft", func() { m.ShiftLeft(n) })
		testutil.MustPanic(t, "ShiftRight", func() { m.ShiftRight(n) })
	}

	up := bitset.New(60, 62).Rotate(5)
	if !up.Equal(bitset.New(1, 3)) {
		t.Fatalf("expected Rotate(5) to wrap to {1,3}, got %v", up)
	}
	if !up.Rotate(-5).Equal(bitset.New(60, 62)) {
		t.Fatal("expected Rotate(-5) to undo Rotate(5)")
	}
	if !m.Rotate(0).Equal(m) || !m.Rotate(64).Equal(m) || !m.Rotate(-64).Equal(m) {
		t.Fatal("expected full-turn rotations to be identity")
	}

	for n := 1; n < 64; n++ {
		viaShift := m.ShiftLeft(n).Union(m.ShiftRight(64 - n))
		if !m.Rotate(n).Equal(viaShift) {
			t.Fatalf("Rotate(%d) disagrees with shift composition", n)
		}
	}
}

func TestValueSemantics(t *testing.T) {
	a := bitset.New(1, 2)
	b := a
	b = b.Add(3)
	if !a.Equal(bitset.New(1, 2)) || !b.Equal(bitset.New(1, 2, 3)) {
		t.Fatal("expected Add to return a new value, leaving the receiver untouched")
	}

	m := map[bitset.Set]string{}
	m[bitset.New(1, 2)] = "letters"
	if m[bitset.New(2, 1)] != "letters" {
		t.Fatal("expected Set to work as map key regardless of construction order")
	}
	if _, ok := m[bitset.New(1, 3)]; ok {
		t.Fatal("expected distinct sets to have distinct keys")
	}

	ss := set.New(a, bitset.New(3))
	if ss.Len() != 2 {
		t.Fatalf("expected Set usable as set.Set element, got Len %d", ss.Len())
	}
}

func TestSeq(t *testing.T) {
	s := bitset.New(9, 2, 25)
	if got := s.Positions(); !slices.Equal(got, []int{2, 9, 25}) {
		t.Fatalf("expected ascending positions [2 9 25], got %v", got)
	}

	var got []int
	for p := range s.Seq() {
		got = append(got, p)
		if len(got) == 2 {
			break
		}
	}
	if !slices.Equal(got, []int{2, 9}) {
		t.Fatalf("expected early-stopped Seq [2 9], got %v", got)
	}
}

func TestFromSeq(t *testing.T) {
	s := bitset.FromSeq(slices.Values([]int{30, 1, 30, 5}))
	if !s.Equal(bitset.New(1, 5, 30)) {
		t.Fatalf("unexpected FromSeq result: %v", s)
	}
}

func TestString(t *testing.T) {
	if got := bitset.New(2, 25, 9).String(); got != "{2,9,25}" {
		t.Fatalf("unexpected String: %q", got)
	}
	if got := bitset.New().String(); got != "∅" {
		t.Fatalf("expected ∅ for empty, got %q", got)
	}
}

// TestOracle cross-checks every operation against set.Set on random
// position subsets, so the bit tricks are validated by their set meaning.
func TestOracle(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 2026))
	random := func() (bitset.Set, *set.Set[int]) {
		m := bitset.New()
		o := set.New[int]()
		for k := 0; k < rng.IntN(40); k++ {
			p := rng.IntN(64)
			m = m.Add(p)
			o.Add(p)
		}
		return m, o
	}
	positions := func(o *set.Set[int]) []int {
		out := make([]int, 0, o.Len())
		for p := range o.Seq() {
			out = append(out, p)
		}
		slices.Sort(out)
		return out
	}

	for iter := 0; iter < 300; iter++ {
		a, oa := random()
		b, ob := random()

		if a.Len() != oa.Len() {
			t.Fatalf("iter %d: Len mismatch: %d vs %d", iter, a.Len(), oa.Len())
		}
		for p := 0; p < 64; p++ {
			if a.Has(p) != oa.Has(p) {
				t.Fatalf("iter %d: Has(%d) mismatch", iter, p)
			}
		}
		if !slices.Equal(a.Positions(), positions(oa)) {
			t.Fatalf("iter %d: Positions mismatch: %v vs %v", iter, a.Positions(), positions(oa))
		}

		check := func(label string, got bitset.Set, want *set.Set[int]) {
			t.Helper()
			if !slices.Equal(got.Positions(), positions(want)) {
				t.Fatalf("iter %d: %s: got %v, want %v", iter, label, got.Positions(), positions(want))
			}
		}

		check("Union", a.Union(b), oa.Union(ob))
		check("Intersect", a.Intersect(b), oa.Intersect(ob))
		check("Difference", a.Difference(b), oa.Difference(ob))
		check("SymmetricDifference", a.SymmetricDifference(b), oa.SymmetricDifference(ob))

		if a.Equal(b) != oa.Equal(ob) {
			t.Fatalf("iter %d: Equal mismatch", iter)
		}
		if a.IsSubset(b) != oa.IsSubset(ob) {
			t.Fatalf("iter %d: IsSubset mismatch", iter)
		}
		if a.IsSuperset(b) != oa.IsSuperset(ob) {
			t.Fatalf("iter %d: IsSuperset mismatch", iter)
		}
		if a.Overlaps(b) != oa.Overlaps(ob) {
			t.Fatalf("iter %d: Overlaps mismatch", iter)
		}
		if a.Disjoint(b) != !oa.Overlaps(ob) {
			t.Fatalf("iter %d: Disjoint mismatch", iter)
		}

		probe := []int{rng.IntN(64), rng.IntN(64), rng.IntN(64)}
		wantAll, wantAny := true, false
		for _, p := range probe {
			wantAll = wantAll && oa.Has(p)
			wantAny = wantAny || oa.Has(p)
		}
		if a.HasAll(probe...) != wantAll {
			t.Fatalf("iter %d: HasAll(%v) mismatch", iter, probe)
		}
		if a.HasAny(probe...) != wantAny {
			t.Fatalf("iter %d: HasAny(%v) mismatch", iter, probe)
		}

		wantProper := oa.IsSubset(ob) && oa.Len() != ob.Len()
		if a.IsProperSubset(b) != wantProper {
			t.Fatalf("iter %d: IsProperSubset mismatch", iter)
		}
	}
}
