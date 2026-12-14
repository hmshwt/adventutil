package set_test

import (
	"cmp"
	"slices"
	"testing"

	"go.krafteer.com/adventutil/set"
)

// sorted collects the elements of s in sorted order, since Set iteration
// order is unspecified.
func sorted[T cmp.Ordered](s *set.Set[T]) []T {
	out := make([]T, 0, s.Len())
	for v := range s.Seq() {
		out = append(out, v)
	}
	slices.Sort(out)
	return out
}

func sortedPairs[T cmp.Ordered](t *testing.T, sets ...*set.Set[T]) [][]T {
	t.Helper()
	out := make([][]T, len(sets))
	for i, s := range sets {
		out[i] = sorted(s)
	}
	return out
}

func TestNewAndBasics(t *testing.T) {
	s := set.New(3, 1, 2, 1, 3)
	if got := sorted(s); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("expected duplicates ignored, got %v", got)
	}
	if s.Len() != 3 {
		t.Fatalf("expected Len 3, got %d", s.Len())
	}
	if !s.Has(2) || s.Has(9) {
		t.Fatal("unexpected Has results")
	}

	s.Add(4, 5)
	if s.Len() != 5 || !s.Has(4) {
		t.Fatalf("expected Add to insert 4,5, got Len %d", s.Len())
	}

	s.Remove(1, 99)
	if s.Has(1) || s.Len() != 4 {
		t.Fatalf("expected Remove to delete 1 and ignore 99, got Len %d", s.Len())
	}

	s.Clear()
	if !s.IsEmpty() || s.Len() != 0 || s.Has(4) {
		t.Fatal("expected Clear to empty the set")
	}
	s.Add(6)
	if !s.Has(6) || s.Len() != 1 {
		t.Fatal("expected the set to be refillable after Clear")
	}

	var zero set.Set[int]
	zero.Clear() // must be a no-op on the zero value
	if !zero.IsEmpty() {
		t.Fatal("expected Clear on the zero value to be a no-op")
	}
}

func TestZeroValueUsable(t *testing.T) {
	var s set.Set[int]
	if !s.IsEmpty() || s.Len() != 0 || s.Has(1) {
		t.Fatal("expected zero value to behave as empty set")
	}
	if _, ok := s.Pop(); ok {
		t.Fatal("expected Pop on zero value to fail")
	}
	if got := len(s.Items()); got != 0 {
		t.Fatalf("expected Items on zero value to be empty, got %d", got)
	}
	s.Add(1)
	s.Remove(1)
	if !s.IsEmpty() {
		t.Fatal("expected Add/Remove to work on zero value")
	}
}

func TestFromSeq(t *testing.T) {
	s := set.FromSeq(slices.Values([]string{"a", "b", "a", "c"}))
	if got := sorted(s); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("unexpected FromSeq result: %v", got)
	}
}

func TestMake(t *testing.T) {
	s := set.Make[int](100)
	if !s.IsEmpty() {
		t.Fatal("expected Make to return an empty set")
	}
	s.Add(1)
	if s.Len() != 1 || !s.Has(1) {
		t.Fatal("expected Make result to be usable")
	}
}

func TestClone(t *testing.T) {
	s := set.New(1, 2)
	c := s.Clone()
	c.Add(3)
	s.Remove(1)
	if got := sorted(s); !slices.Equal(got, []int{2}) {
		t.Fatalf("expected clone to share no storage, original now %v", got)
	}
	if got := sorted(c); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("expected clone to be independent, got %v", got)
	}
}

func TestPopDrainsAll(t *testing.T) {
	want := []int{1, 2, 3, 4, 5}
	s := set.New(want...)
	seen := make(map[int]bool)
	for range len(want) {
		v, ok := s.Pop()
		if !ok || seen[v] {
			t.Fatalf("unexpected Pop result %d, %v", v, ok)
		}
		seen[v] = true
	}
	if !s.IsEmpty() {
		t.Fatalf("expected Pop to drain the set, Len %d remains", s.Len())
	}
	if _, ok := s.Pop(); ok {
		t.Fatal("expected Pop on drained set to fail")
	}
}

func TestAlgebra(t *testing.T) {
	a := set.New(1, 2, 3)
	b := set.New(3, 4)
	c := set.New(5, 6)

	if got := sorted(a.Union(b)); !slices.Equal(got, []int{1, 2, 3, 4}) {
		t.Fatalf("unexpected Union: %v", got)
	}
	if got := sorted(a.Union(b, c)); !slices.Equal(got, []int{1, 2, 3, 4, 5, 6}) {
		t.Fatalf("unexpected variadic Union: %v", got)
	}
	if got := sorted(a.Union()); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("expected Union with no args to copy, got %v", got)
	}
	dup := a.Union()
	dup.Add(99)
	if a.Has(99) {
		t.Fatal("expected Union with no args to copy, not alias the receiver")
	}
	if !slices.Equal(sorted(a.UnionGrow(b)), sorted(a.Union(b))) {
		t.Fatal("expected UnionGrow to produce the same elements as Union")
	}

	if got := sorted(a.Intersect(b)); !slices.Equal(got, []int{3}) {
		t.Fatalf("unexpected Intersect: %v", got)
	}
	if got := sorted(a.Intersect(set.New(2, 3), set.New(3))); !slices.Equal(got, []int{3}) {
		t.Fatalf("unexpected three-way Intersect: %v", got)
	}
	if got := sorted(a.Intersect(c)); len(got) != 0 {
		t.Fatalf("expected disjoint Intersect to be empty, got %v", got)
	}

	if got := sorted(a.Difference(b)); !slices.Equal(got, []int{1, 2}) {
		t.Fatalf("unexpected Difference: %v", got)
	}
	if got := sorted(a.Difference(b, set.New(2))); !slices.Equal(got, []int{1}) {
		t.Fatalf("unexpected variadic Difference: %v", got)
	}
	if got := sorted(a.Difference()); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("expected Difference with no args to copy, got %v", got)
	}

	if got := sorted(a.SymmetricDifference(b)); !slices.Equal(got, []int{1, 2, 4}) {
		t.Fatalf("unexpected SymmetricDifference: %v", got)
	}

	// All algebra must leave the inputs unmodified.
	before := sortedPairs(t, a, b, c)
	_, _, _ = a.Union(b, c), a.Intersect(b), a.Difference(b, c)
	_, _, _ = a.SymmetricDifference(b), b.SymmetricDifference(a), a.UnionGrow(b)
	after := sortedPairs(t, a, b, c)
	for i := range before {
		if !slices.Equal(before[i], after[i]) {
			t.Fatalf("algebra modified input %d: %v -> %v", i, before[i], after[i])
		}
	}
}

func TestInPlaceAlgebra(t *testing.T) {
	a := set.New(1, 2, 3)
	b := set.New(3, 4)

	a.AddAll(b)
	if got := sorted(a); !slices.Equal(got, []int{1, 2, 3, 4}) {
		t.Fatalf("unexpected AddAll: %v", got)
	}

	a.RemoveAll(set.New(1), set.New(4))
	if got := sorted(a); !slices.Equal(got, []int{2, 3}) {
		t.Fatalf("unexpected RemoveAll: %v", got)
	}

	a.RetainAll(set.New(2), set.New(2, 9))
	if got := sorted(a); !slices.Equal(got, []int{2}) {
		t.Fatalf("unexpected RetainAll: %v", got)
	}

	zero := new(set.Set[int])
	zero.AddAll(b)
	if got := sorted(zero); !slices.Equal(got, []int{3, 4}) {
		t.Fatalf("expected AddAll to work on zero value, got %v", got)
	}
	zero.RemoveAll(set.New(3, 4))
	if !zero.IsEmpty() {
		t.Fatalf("expected RemoveAll to work on lazily initialized set, got %v", sorted(zero))
	}
	never := new(set.Set[int])
	never.RemoveAll(set.New(1))
	if !never.IsEmpty() {
		t.Fatal("expected RemoveAll on zero value to be a no-op")
	}
}

func TestPredicates(t *testing.T) {
	a := set.New(1, 2, 3)
	b := set.New(2, 3)
	c := set.New(4, 5)

	if !a.Equal(set.New(3, 2, 1)) || a.Equal(b) {
		t.Fatal("unexpected Equal results")
	}
	if !b.IsSubset(a) || a.IsSubset(b) || !a.IsSuperset(b) {
		t.Fatal("unexpected subset/superset results")
	}
	if !a.IsSubset(a) || !a.IsSuperset(a) {
		t.Fatal("expected sets to contain themselves")
	}
	if a.Overlaps(b) == false || a.Overlaps(c) == true {
		t.Fatal("unexpected Overlaps results")
	}
	if set.New[int]().Overlaps(c) {
		t.Fatal("expected empty set to overlap nothing")
	}
}

func TestIterationAndItems(t *testing.T) {
	s := set.New("a", "b", "c")

	if got := sorted(s); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("unexpected Seq contents: %v", got)
	}
	items := s.Items()
	slices.Sort(items)
	if !slices.Equal(items, []string{"a", "b", "c"}) {
		t.Fatalf("unexpected Items contents: %v", items)
	}

	count := 0
	for range s.Seq() {
		count++
		break
	}
	if count != 1 {
		t.Fatalf("expected Seq to stop early on break, ran %d times", count)
	}

	buf := make([]string, 0, 3)
	buf = s.ItemsInto(buf)
	slices.Sort(buf)
	if !slices.Equal(buf, []string{"a", "b", "c"}) {
		t.Fatalf("unexpected ItemsInto contents: %v", buf)
	}
	buf = s.ItemsInto(buf)
	slices.Sort(buf)
	if !slices.Equal(buf, []string{"a", "b", "c"}) {
		t.Fatalf("expected ItemsInto to reset dst, got %v", buf)
	}
	if got := sorted(s); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatal("expected iteration to not consume the set")
	}
}
