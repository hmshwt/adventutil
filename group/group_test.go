package group_test

import (
	"iter"
	"slices"
	"testing"

	"go.krafteer.com/adventutil/group"
	"go.krafteer.com/adventutil/internal/testutil"
	"go.krafteer.com/adventutil/set"
)

func TestCollect(t *testing.T) {
	var letters iter.Seq2[byte, int] = func(yield func(byte, int) bool) {
		for i, c := range []byte("abracadabra") {
			if !yield(c, i) {
				return
			}
		}
	}
	positions := group.Collect(letters)
	if want := []int{0, 3, 5, 7, 10}; !slices.Equal(positions['a'], want) {
		t.Fatalf("expected positions %v for 'a', got %v", want, positions['a'])
	}
	if !slices.Equal(positions['b'], []int{1, 8}) || !slices.Equal(positions['r'], []int{2, 9}) {
		t.Fatalf("unexpected buckets: %v", positions)
	}
	if len(positions) != 5 {
		t.Fatalf("expected 5 buckets, got %d", len(positions))
	}

	byIdx := group.Collect(slices.All([]byte("aab")))
	if !slices.Equal(byIdx[0], []byte{'a'}) || !slices.Equal(byIdx[1], []byte{'a'}) || !slices.Equal(byIdx[2], []byte{'b'}) || len(byIdx) != 3 {
		t.Fatalf("unexpected grouping: %v", byIdx)
	}

	if empty := group.Collect(slices.All([]byte(nil))); len(empty) != 0 {
		t.Fatalf("expected empty result for empty seq, got %v", empty)
	}
}

func TestBySet(t *testing.T) {
	var pairs iter.Seq2[byte, int] = func(yield func(byte, int) bool) {
		yield('a', 1)
		yield('a', 2)
		yield('a', 1) // duplicate pair, dropped
		yield('b', 1)
	}
	grouped := group.BySet(pairs)
	if !grouped['a'].Has(1) || !grouped['a'].Has(2) || grouped['a'].Len() != 2 {
		t.Fatalf("expected deduplicated bucket {1, 2}, got %v", grouped['a'])
	}
	if !grouped['b'].Has(1) || grouped['b'].Len() != 1 || len(grouped) != 2 {
		t.Fatalf("unexpected grouping: %v", grouped)
	}

	if empty := group.BySet(slices.All([]byte(nil))); len(empty) != 0 {
		t.Fatalf("expected empty result for empty seq, got %v", empty)
	}
}

func TestAddRemoveHas(t *testing.T) {
	m := make(map[byte][]int)

	group.Add(m, 'a', 1)
	group.Add(m, 'a', 2)
	group.Add(m, 'a', 1)
	if want := []int{1, 2, 1}; !slices.Equal(m['a'], want) {
		t.Fatalf("expected bucket %v, got %v", want, m['a'])
	}
	if !group.Has(m, 'a', 2) || group.Has(m, 'a', 3) || group.Has(m, 'b', 1) {
		t.Fatal("unexpected Has results")
	}

	if !group.Remove(m, 'a', 1) {
		t.Fatal("expected removal of first occurrence")
	}
	if want := []int{2, 1}; !slices.Equal(m['a'], want) {
		t.Fatalf("expected only the first occurrence removed, got %v", m['a'])
	}
	if !group.Remove(m, 'a', 2) || !group.Remove(m, 'a', 1) {
		t.Fatal("expected remaining removals")
	}
	if _, ok := m['a']; ok || len(m) != 0 {
		t.Fatalf("expected emptied bucket's key deleted, got %v", m)
	}

	if group.Remove(m, 'a', 1) || group.Remove(m, 'b', 1) || group.Has(m, 'b', 1) {
		t.Fatal("expected false for missing keys and values")
	}

	partial := map[byte][]int{'a': {1, 2}}
	if group.Remove(partial, 'a', 3) || !slices.Equal(partial['a'], []int{1, 2}) {
		t.Fatalf("expected missing value to leave the bucket untouched, got %v", partial['a'])
	}

	var nilMap map[byte][]int
	if group.Has(nilMap, 'a', 1) || group.Remove(nilMap, 'a', 1) {
		t.Fatal("expected nil map to report false")
	}
	testutil.MustPanic(t, "Add on nil map", func() { group.Add(nilMap, 'a', 1) })
}

func TestAddSetRemoveSetHasSet(t *testing.T) {
	m := make(map[byte]*set.Set[int])

	group.AddSet(m, 'a', 1)
	group.AddSet(m, 'a', 2)
	group.AddSet(m, 'a', 1)
	if !m['a'].Has(1) || !m['a'].Has(2) || m['a'].Len() != 2 {
		t.Fatalf("expected deduplicated bucket {1, 2}, got %v", m['a'])
	}
	if !group.HasSet(m, 'a', 1) || group.HasSet(m, 'a', 3) || group.HasSet(m, 'b', 1) {
		t.Fatal("unexpected HasSet results")
	}

	if !group.RemoveSet(m, 'a', 1) || group.RemoveSet(m, 'a', 1) {
		t.Fatal("expected second removal to report false")
	}
	if _, ok := m['a']; !ok || m['a'].Len() != 1 {
		t.Fatalf("expected live bucket {2} to keep its key, got %v", m['a'])
	}
	if !group.RemoveSet(m, 'a', 2) {
		t.Fatal("expected removal of last value")
	}
	if _, ok := m['a']; ok || len(m) != 0 {
		t.Fatalf("expected emptied bucket's key deleted, got %v", m)
	}

	if group.RemoveSet(m, 'b', 1) || group.HasSet(m, 'b', 1) {
		t.Fatal("expected false for missing keys and values")
	}

	var nilMap map[byte]*set.Set[int]
	if group.HasSet(nilMap, 'a', 1) || group.RemoveSet(nilMap, 'a', 1) {
		t.Fatal("expected nil map to report false")
	}
	testutil.MustPanic(t, "AddSet on nil map", func() { group.AddSet(nilMap, 'a', 1) })
}
