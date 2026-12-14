package bitset_test

import (
	"testing"

	"go.krafteer.com/adventutil/bitset"
	"go.krafteer.com/adventutil/set"
)

func BenchmarkHas(b *testing.B) {
	s := bitset.New(1, 5, 9, 40, 63)
	b.ReportAllocs()
	for b.Loop() {
		for p := 0; p < 64; p++ {
			s.Has(p)
		}
	}
}

func BenchmarkLen(b *testing.B) {
	s := bitset.New(1, 5, 9, 40, 63)
	b.ReportAllocs()
	for b.Loop() {
		if s.Len() == 0 {
			b.Fatal("empty")
		}
	}
}

func BenchmarkUnion(b *testing.B) {
	a := bitset.New(1, 5, 9, 40, 63)
	o := bitset.New(2, 9, 17, 41)
	b.ReportAllocs()
	for b.Loop() {
		if a.Union(o).Len() == 0 {
			b.Fatal("empty")
		}
	}
}

func BenchmarkSeq(b *testing.B) {
	s := bitset.New(1, 5, 9, 40, 63)
	b.ReportAllocs()
	for b.Loop() {
		for p := range s.Seq() {
			_ = p
		}
	}
}

func BenchmarkPositions(b *testing.B) {
	s := bitset.New(1, 5, 9, 40, 63)
	b.ReportAllocs()
	for b.Loop() {
		if len(s.Positions()) == 0 {
			b.Fatal("empty")
		}
	}
}

// BenchmarkSetUnionForComparison measures the same operation on the hash
// set, to keep the cost difference visible.
func BenchmarkSetUnionForComparison(b *testing.B) {
	a := set.New(1, 5, 9, 40, 63)
	o := set.New(2, 9, 17, 41)
	b.ReportAllocs()
	for b.Loop() {
		if a.Union(o).Len() == 0 {
			b.Fatal("empty")
		}
	}
}
