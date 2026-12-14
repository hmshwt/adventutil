package interval_test

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"go.krafteer.com/adventutil/interval"
)

func spanSlices[T interval.Integer](t *testing.T, rs ...*interval.Ranges[T]) [][]interval.Span[T] {
	t.Helper()
	out := make([][]interval.Span[T], len(rs))
	for i, r := range rs {
		out[i] = r.Spans()
	}
	return out
}

func TestNewNormalizes(t *testing.T) {
	r := interval.New(
		interval.Span[int]{20, 30},
		interval.Span[int]{1, 3},
		interval.Span[int]{4, 6},
		interval.Span[int]{7, 9},
		interval.Span[int]{15, 19},
		interval.Span[int]{40, 39},
	)
	want := [][]interval.Span[int]{{{1, 9}, {15, 30}}}
	if got := spanSlices(t, r); !slices.Equal(got[0], want[0]) {
		t.Fatalf("expected [1-9] [15-30] (overlap+adjacency merged, empty dropped), got %v", got[0])
	}
}

func TestSpanBasics(t *testing.T) {
	if got := (interval.Span[int]{-5, 5}).Len(); got != 11 {
		t.Fatalf("expected signed span Len 11, got %d", got)
	}
	if got := (interval.Span[uint8]{0, 255}).Len(); got != 256 {
		t.Fatalf("expected full uint8 span Len 256, got %d", got)
	}
	if got := (interval.Span[int64]{math.MaxInt64 - 1, math.MaxInt64}).Len(); got != 2 {
		t.Fatalf("expected top-edge span Len 2, got %d", got)
	}
	if got := (interval.Span[int]{5, 4}).Len(); got != 0 {
		t.Fatalf("expected empty span Len 0, got %d", got)
	}
	if got := (interval.Span[int]{3, 1}).Len(); got != 0 {
		t.Fatalf("expected empty span Len 0 without uint64 wrap, got %d", got)
	}
	if got := (interval.Span[int]{-3, -5}).Len(); got != 0 {
		t.Fatalf("expected negative empty span Len 0, got %d", got)
	}
	if !(interval.Span[int]{5, 4}).Empty() || (interval.Span[int]{5, 5}).Empty() {
		t.Fatal("unexpected Empty results")
	}
	if !(interval.Span[int]{2, 4}).Contains(3) || (interval.Span[int]{2, 4}).Contains(1) || (interval.Span[int]{2, 4}).Contains(5) {
		t.Fatal("unexpected Span.Contains results")
	}
	if _, ok := interval.Overlap(interval.Span[int]{1, 3}, interval.Span[int]{5, 9}); ok {
		t.Fatal("expected disjoint spans not to overlap")
	}
	if hit, ok := interval.Overlap(interval.Span[int]{1, 5}, interval.Span[int]{3, 9}); !ok || hit != (interval.Span[int]{3, 5}) {
		t.Fatalf("expected overlap [3-5], got %v ok=%v", hit, ok)
	}
}

func TestCut(t *testing.T) {
	cases := []struct {
		s, by interval.Span[int]
		want  []interval.Span[int]
	}{
		{interval.Span[int]{1, 10}, interval.Span[int]{4, 6}, []interval.Span[int]{{1, 3}, {7, 10}}},
		{interval.Span[int]{1, 10}, interval.Span[int]{1, 4}, []interval.Span[int]{{5, 10}}},
		{interval.Span[int]{1, 10}, interval.Span[int]{7, 10}, []interval.Span[int]{{1, 6}}},
		{interval.Span[int]{1, 10}, interval.Span[int]{1, 10}, nil},
		{interval.Span[int]{1, 10}, interval.Span[int]{0, 20}, nil},
		{interval.Span[int]{1, 10}, interval.Span[int]{20, 30}, []interval.Span[int]{{1, 10}}},
		{interval.Span[int]{1, 10}, interval.Span[int]{-5, 0}, []interval.Span[int]{{1, 10}}},
		{interval.Span[int]{1, 10}, interval.Span[int]{-5, 3}, []interval.Span[int]{{4, 10}}},
		{interval.Span[int]{1, 10}, interval.Span[int]{5, 4}, []interval.Span[int]{{1, 10}}},
		{interval.Span[int]{1, 10}, interval.Span[int]{-2, -3}, []interval.Span[int]{{1, 10}}},
		{interval.Span[int]{5, 4}, interval.Span[int]{0, 100}, nil},
	}
	for _, c := range cases {
		got := interval.Cut(c.s, c.by)
		if !slices.Equal(got, c.want) {
			t.Fatalf("Cut(%v, %v): expected %v, got %v", c.s, c.by, c.want, got)
		}
	}
}

func TestZeroValueUsable(t *testing.T) {
	var r interval.Ranges[int]
	if !r.IsEmpty() || r.Len() != 0 {
		t.Fatal("expected zero value to behave as empty")
	}
	if r.Contains(1) || r.OverlapsSpan(interval.Span[int]{0, 100}) {
		t.Fatal("expected zero value to contain nothing")
	}
	if got := r.String(); got != "∅" {
		t.Fatalf("expected ∅, got %q", got)
	}
	r.Add(interval.Span[int]{5, 6})
	r.Remove(interval.Span[int]{5, 6})
	if !r.IsEmpty() {
		t.Fatal("expected Add/Remove to work on zero value")
	}
}

func TestSingleCloneMake(t *testing.T) {
	if !interval.Single(4, 2).IsEmpty() {
		t.Fatal("expected Single with lo>hi to be empty")
	}
	r := interval.Single(2, 4)
	if got := spanSlices(t, r)[0]; !slices.Equal(got, []interval.Span[int]{{2, 4}}) {
		t.Fatalf("unexpected Single: %v", got)
	}

	c := r.Clone()
	c.Add(interval.Span[int]{10, 12})
	if len(r.Spans()) != 1 || !slices.Equal(spanSlices(t, r)[0], []interval.Span[int]{{2, 4}}) {
		t.Fatal("expected Clone to share no storage")
	}

	m := interval.Make[int](8)
	for i := 0; i < 8; i++ {
		m.Add(interval.Span[int]{i * 10, i*10 + 5})
	}
	if len(m.Spans()) != 8 {
		t.Fatalf("expected Make+Add to keep 8 spans, got %d", len(m.Spans()))
	}
}

func TestFromSpans(t *testing.T) {
	r := interval.FromSpans(slices.Values([]interval.Span[int]{{10, 12}, {1, 2}, {3, 9}, {50, 40}}))
	want := []interval.Span[int]{{1, 12}}
	if got := spanSlices(t, r)[0]; !slices.Equal(got, want) {
		t.Fatalf("expected [1-12], got %v", got)
	}
}

func TestContainsBoundaries(t *testing.T) {
	r := interval.New(interval.Span[int]{-10, -5}, interval.Span[int]{2, 4}, interval.Span[int]{7, 9})
	for _, v := range []int{-10, -7, -5, 2, 3, 4, 7, 8, 9} {
		if !r.Contains(v) {
			t.Fatalf("expected Contains(%d)", v)
		}
	}
	for _, v := range []int{-11, -4, 1, 5, 6, 10} {
		if r.Contains(v) {
			t.Fatalf("expected !Contains(%d)", v)
		}
	}
}

func TestContainsSpanAndOverlapsSpan(t *testing.T) {
	r := interval.New(interval.Span[int]{2, 4}, interval.Span[int]{7, 9})

	if !r.ContainsSpan(interval.Span[int]{2, 4}) || !r.ContainsSpan(interval.Span[int]{3, 3}) || !r.ContainsSpan(interval.Span[int]{8, 9}) {
		t.Fatal("expected containment within single spans")
	}
	if r.ContainsSpan(interval.Span[int]{4, 7}) || r.ContainsSpan(interval.Span[int]{1, 3}) {
		t.Fatal("expected multi-span or straddling queries not contained")
	}
	if !r.ContainsSpan(interval.Span[int]{5, 4}) {
		t.Fatal("expected empty query to be vacuously contained")
	}

	if !r.OverlapsSpan(interval.Span[int]{4, 7}) || !r.OverlapsSpan(interval.Span[int]{-100, 2}) || !r.OverlapsSpan(interval.Span[int]{3, 3}) {
		t.Fatal("expected overlaps on touching spans")
	}
	if r.OverlapsSpan(interval.Span[int]{5, 6}) || r.OverlapsSpan(interval.Span[int]{10, 20}) {
		t.Fatal("expected gap and beyond queries not to overlap")
	}
	if r.OverlapsSpan(interval.Span[int]{5, 4}) {
		t.Fatal("expected empty span to never overlap")
	}
}

func TestMinMax(t *testing.T) {
	var empty interval.Ranges[int]
	if _, ok := empty.Min(); ok {
		t.Fatal("expected Min on empty to fail")
	}
	if _, ok := empty.Max(); ok {
		t.Fatal("expected Max on empty to fail")
	}
	r := interval.New(interval.Span[int]{-5, 2}, interval.Span[int]{40, 44})
	if lo, _ := r.Min(); lo != -5 {
		t.Fatalf("expected Min -5, got %d", lo)
	}
	if hi, _ := r.Max(); hi != 44 {
		t.Fatalf("expected Max 44, got %d", hi)
	}
}

func TestAlgebra(t *testing.T) {
	a := interval.New(interval.Span[int]{1, 5}, interval.Span[int]{10, 12})
	b := interval.New(interval.Span[int]{5, 8}, interval.Span[int]{20, 21})

	u := a.Union(b)
	wantU := []interval.Span[int]{{1, 8}, {10, 12}, {20, 21}}
	if got := spanSlices(t, u)[0]; !slices.Equal(got, wantU) {
		t.Fatalf("expected Union %v (adjacent 5s merged), got %v", wantU, got)
	}

	ix := a.Intersect(b)
	wantIx := []interval.Span[int]{{5, 5}}
	if got := spanSlices(t, ix)[0]; !slices.Equal(got, wantIx) {
		t.Fatalf("expected Intersect [5-5], got %v", got)
	}

	df := a.Difference(b)
	wantDf := []interval.Span[int]{{1, 4}, {10, 12}}
	if got := spanSlices(t, df)[0]; !slices.Equal(got, wantDf) {
		t.Fatalf("expected Difference [1-4] [10-12], got %v", got)
	}

	sd := a.SymmetricDifference(b)
	wantSd := []interval.Span[int]{{1, 4}, {6, 8}, {10, 12}, {20, 21}}
	if got := spanSlices(t, sd)[0]; !slices.Equal(got, wantSd) {
		t.Fatalf("expected SymmetricDifference %v, got %v", wantSd, got)
	}

	if got := spanSlices(t, a.Union())[0]; !slices.Equal(got, spanSlices(t, a)[0]) {
		t.Fatal("expected Union with no arguments to copy")
	}
	if got := spanSlices(t, a.Difference())[0]; !slices.Equal(got, spanSlices(t, a)[0]) {
		t.Fatal("expected Difference with no arguments to copy")
	}
	if !a.Equal(interval.New(interval.Span[int]{1, 5}, interval.Span[int]{10, 12})) {
		t.Fatal("expected Equal on same coverage")
	}
	if a.Equal(b) {
		t.Fatal("expected !Equal on different coverage")
	}
	if a.Equal(interval.New(interval.Span[int]{0, 6}, interval.Span[int]{10, 12})) {
		t.Fatal("expected [0-6] to differ from [1-5]")
	}
}

func TestCanonicalEqual(t *testing.T) {
	a := interval.New(interval.Span[int]{1, 3}, interval.Span[int]{4, 6})
	b := interval.New(interval.Span[int]{1, 6})
	if !a.Equal(b) {
		t.Fatal("expected adjacent-merged form to equal single span")
	}
	if !b.IsSuperset(interval.New(interval.Span[int]{2, 5})) || !interval.New(interval.Span[int]{2, 5}).IsSubset(b) {
		t.Fatal("expected subset relations across merge")
	}
}

func TestSubsetSupersetOverlaps(t *testing.T) {
	a := interval.New(interval.Span[int]{1, 5}, interval.Span[int]{10, 12})
	sub := interval.New(interval.Span[int]{2, 3}, interval.Span[int]{11, 11})
	big := interval.New(interval.Span[int]{0, 20})

	if !sub.IsSubset(a) || !a.IsSuperset(sub) {
		t.Fatal("expected sub ⊆ a")
	}
	if a.IsSubset(sub) || sub.IsSuperset(a) {
		t.Fatal("expected subset relation to be directional")
	}
	if !a.IsSubset(big) || big.IsSubset(a) {
		t.Fatal("expected a ⊆ big")
	}
	if !a.Overlaps(interval.New(interval.Span[int]{5, 6})) {
		t.Fatal("expected overlap at touching-but-covering spans")
	}
	if !a.Overlaps(interval.New(interval.Span[int]{12, 40})) {
		t.Fatal("expected overlap at 12")
	}
	if a.Overlaps(interval.New(interval.Span[int]{6, 9})) {
		t.Fatal("expected gap [6-9] not to overlap")
	}
	if empty := interval.New[int](); a.Overlaps(empty) || empty.Overlaps(a) {
		t.Fatal("expected empty to overlap nothing")
	}
}

func TestInPlaceAddRemove(t *testing.T) {
	r := interval.Make[int](0)
	r.Add(interval.Span[int]{10, 20}, interval.Span[int]{30, 40})
	r.AddPoint(25)
	want := []interval.Span[int]{{10, 20}, {25, 25}, {30, 40}}
	if got := spanSlices(t, r)[0]; !slices.Equal(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}

	r.AddPoint(21)
	want = []interval.Span[int]{{10, 21}, {25, 25}, {30, 40}}
	if got := spanSlices(t, r)[0]; !slices.Equal(got, want) {
		t.Fatalf("expected adjacency merge %v, got %v", want, got)
	}

	r.Add(interval.Span[int]{26, 29})
	want = []interval.Span[int]{{10, 21}, {25, 40}}
	if got := spanSlices(t, r)[0]; !slices.Equal(got, want) {
		t.Fatalf("expected two-sided absorb %v, got %v", want, got)
	}

	r.Remove(interval.Span[int]{30, 33})
	want = []interval.Span[int]{{10, 21}, {25, 29}, {34, 40}}
	if got := spanSlices(t, r)[0]; !slices.Equal(got, want) {
		t.Fatalf("expected middle cut %v, got %v", want, got)
	}

	r.Remove(interval.Span[int]{15, 18}, interval.Span[int]{10, 12})
	want = []interval.Span[int]{{13, 14}, {19, 21}, {25, 29}, {34, 40}}
	if got := spanSlices(t, r)[0]; !slices.Equal(got, want) {
		t.Fatalf("expected end cuts %v, got %v", want, got)
	}

	r.Remove(interval.Span[int]{22, 24}, interval.Span[int]{100, 200}, interval.Span[int]{50, 49})
	if got := spanSlices(t, r)[0]; !slices.Equal(got, want) {
		t.Fatal("expected gap and out-of-range removes to be ignored")
	}

	r.Clear()
	if !r.IsEmpty() {
		t.Fatal("expected Clear to empty")
	}
}

func TestClearKeepsReusable(t *testing.T) {
	r := interval.New(interval.Span[int]{1, 5}, interval.Span[int]{20, 30})
	r.Clear()
	if !r.IsEmpty() || r.Len() != 0 {
		t.Fatal("expected Clear to empty the Ranges")
	}
	r.Add(interval.Span[int]{7, 9})
	if got := r.Len(); got != 3 {
		t.Fatalf("expected refill after Clear to cover [7-9], got Len %d", got)
	}

	var zero interval.Ranges[int]
	zero.Clear() // must be a no-op on the zero value
	if !zero.IsEmpty() {
		t.Fatal("expected Clear on the zero value to be a no-op")
	}
}

// TestRemoveSplitsSingleSpan pins the case where one remove cuts a single
// stored span into two pieces.
func TestRemoveSplitsSingleSpan(t *testing.T) {
	r := interval.New(interval.Span[int]{1, 100})
	r.Remove(interval.Span[int]{50, 60})
	want := []interval.Span[int]{{1, 49}, {61, 100}}
	if got := spanSlices(t, r)[0]; !slices.Equal(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}

func TestMaxEdgeMerge(t *testing.T) {
	r := interval.New(interval.Span[int64]{1, math.MaxInt64 - 1})
	r.Add(interval.Span[int64]{math.MaxInt64, math.MaxInt64})
	want := []interval.Span[int64]{{1, math.MaxInt64}}
	if got := spanSlices(t, r)[0]; !slices.Equal(got, want) {
		t.Fatalf("expected adjacency at MaxInt64 to merge, got %v", got)
	}

	r.Remove(interval.Span[int64]{math.MaxInt64, math.MaxInt64})
	want = []interval.Span[int64]{{1, math.MaxInt64 - 1}}
	if got := spanSlices(t, r)[0]; !slices.Equal(got, want) {
		t.Fatalf("expected removal at MaxInt64, got %v", got)
	}

	top := interval.New(interval.Span[int64]{1, math.MaxInt64})
	top.Add(interval.Span[int64]{2, 3})
	want = []interval.Span[int64]{{1, math.MaxInt64}}
	if got := spanSlices(t, top)[0]; !slices.Equal(got, want) {
		t.Fatal("expected overlap merge to stay single span without wrap corruption")
	}
	if !top.ContainsSpan(interval.Span[int64]{1, math.MaxInt64}) {
		t.Fatal("expected full coverage to MaxInt64")
	}
}

func TestAddAllRemoveAllRetainAll(t *testing.T) {
	r := interval.New(interval.Span[int]{1, 5})
	a := interval.New(interval.Span[int]{6, 8})
	b := interval.New(interval.Span[int]{10, 12})
	r.AddAll(a, b)
	want := []interval.Span[int]{{1, 8}, {10, 12}}
	if got := spanSlices(t, r)[0]; !slices.Equal(got, want) {
		t.Fatalf("expected AddAll to merge adjacency, got %v", got)
	}

	r.RemoveAll(interval.New(interval.Span[int]{3, 4}))
	want = []interval.Span[int]{{1, 2}, {5, 8}, {10, 12}}
	if got := spanSlices(t, r)[0]; !slices.Equal(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}

	r.RetainAll(interval.New(interval.Span[int]{0, 6}))
	want = []interval.Span[int]{{1, 2}, {5, 6}}
	if got := spanSlices(t, r)[0]; !slices.Equal(got, want) {
		t.Fatalf("expected RetainAll %v, got %v", want, got)
	}

	if !slices.Equal(spanSlices(t, a)[0], []interval.Span[int]{{6, 8}}) || !slices.Equal(spanSlices(t, b)[0], []interval.Span[int]{{10, 12}}) {
		t.Fatal("expected in-place ops not to touch their operands")
	}
}

func TestSeq(t *testing.T) {
	r := interval.New(interval.Span[int]{1, 3}, interval.Span[int]{7, 9})
	var got []interval.Span[int]
	for s := range r.Seq() {
		got = append(got, s)
		if s.Lo == 1 {
			break
		}
	}
	if !slices.Equal(got, []interval.Span[int]{{1, 3}}) {
		t.Fatalf("expected early-stopped Seq [1-3], got %v", got)
	}
}

func TestString(t *testing.T) {
	r := interval.New(interval.Span[int]{-3, -1}, interval.Span[int]{7, 9})
	if got := r.String(); got != "[-3--1] [7-9]" {
		t.Fatalf("unexpected String: %q", got)
	}
}

// TestAlgebraOracle cross-checks the span algebra against brute-force
// membership arrays on a small domain, and verifies the canonical-form
// invariant on every result.
func TestAlgebraOracle(t *testing.T) {
	const domain = 64
	rng := rand.New(rand.NewPCG(2026, 42))

	mark := func(d []bool, s interval.Span[int]) {
		for v := max(s.Lo, 0); v <= min(s.Hi, domain-1); v++ {
			d[v] = true
		}
	}
	randomRanges := func() (*interval.Ranges[int], []bool) {
		d := make([]bool, domain)
		var spans []interval.Span[int]
		for k := 0; k < 6; k++ {
			lo := rng.IntN(domain)
			hi := lo + rng.IntN(12) - 2
			if hi >= domain {
				hi = domain - 1
			}
			s := interval.Span[int]{lo, hi}
			spans = append(spans, s)
			mark(d, s)
		}
		return interval.New(spans...), d
	}
	membership := func(r *interval.Ranges[int], d []bool, label string) {
		t.Helper()
		for v := 0; v < domain; v++ {
			if got, want := r.Contains(v), d[v]; got != want {
				t.Fatalf("%s: value %d: got %v, want %v", label, v, got, want)
			}
		}
		var want uint64
		for _, hit := range d {
			if hit {
				want++
			}
		}
		if got := r.Len(); got != want {
			t.Fatalf("%s: Len: got %d, want %d", label, got, want)
		}
	}

	for iter := 0; iter < 300; iter++ {
		a, da := randomRanges()
		b, db := randomRanges()

		u := a.Union(b)
		du := slices.Clone(da)
		for i := range du {
			du[i] = da[i] || db[i]
		}
		membership(u, du, "Union")

		ix := a.Intersect(b)
		di := slices.Clone(da)
		for i := range di {
			di[i] = da[i] && db[i]
		}
		membership(ix, di, "Intersect")

		df := a.Difference(b)
		dd := slices.Clone(da)
		for i := range dd {
			dd[i] = da[i] && !db[i]
		}
		membership(df, dd, "Difference")

		sd := a.SymmetricDifference(b)
		ds := slices.Clone(da)
		for i := range ds {
			ds[i] = da[i] != db[i]
		}
		membership(sd, ds, "SymmetricDifference")

		rm := sd.Clone()
		rs := interval.Span[int]{rng.IntN(domain), rng.IntN(domain)}
		dr := slices.Clone(ds)
		for i := max(rs.Lo, 0); i <= min(rs.Hi, domain-1); i++ {
			dr[i] = false
		}
		rm.Remove(rs)
		membership(rm, dr, "Remove")

		for label, r := range map[string]*interval.Ranges[int]{"a": a, "b": b, "u": u, "ix": ix, "df": df, "sd": sd} {
			spans := r.Spans()
			for k, s := range spans {
				if s.Empty() {
					t.Fatalf("%s iter %d: empty span stored: %v", label, iter, s)
				}
				if k > 0 {
					if spans[k-1].Lo > s.Lo {
						t.Fatalf("%s iter %d: spans unsorted: %v", label, iter, spans)
					}
					if s.Lo <= spans[k-1].Hi+1 {
						t.Fatalf("%s iter %d: spans overlap or adjacent: %v", label, iter, spans)
					}
				}
			}
		}
	}
}

func TestLargeRangeLen(t *testing.T) {
	r := interval.New(interval.Span[int64]{0, 1 << 62})
	if got := r.Len(); got != 1<<62+1 {
		t.Fatalf("expected Len 2^62+1, got %d", got)
	}
	if got := (interval.Span[int64]{math.MinInt64, math.MaxInt64 - 1}).Len(); got != math.MaxUint64 {
		t.Fatalf("expected near-full domain to count MaxUint64, got %d", got)
	}
}
