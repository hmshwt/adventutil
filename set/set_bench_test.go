package set_test

import (
	"slices"
	"testing"

	"go.krafteer.com/adventutil/set"
)

// benchSize matches the grid benchmarks (140x140 cells).
const benchSize = 19600

func makeBenchSet(n int) *set.Set[int] {
	s := set.Make[int](n)
	for i := range n {
		s.Add(i)
	}
	return s
}

func BenchmarkFromSeq(b *testing.B) {
	values := make([]int, benchSize)
	for i := range values {
		values[i] = i
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = set.FromSeq(slices.Values(values))
	}
}

func BenchmarkAdd(b *testing.B) {
	s := set.Make[int](benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		s.Add(b.N % benchSize)
	}
}

func BenchmarkHasHit(b *testing.B) {
	s := makeBenchSet(benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = s.Has(b.N % benchSize)
	}
}

func BenchmarkHasMiss(b *testing.B) {
	s := makeBenchSet(benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = s.Has(-b.N - 1)
	}
}

func BenchmarkPopChurn(b *testing.B) {
	s := makeBenchSet(benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if v, ok := s.Pop(); ok {
			s.Add(v)
		}
	}
}

func BenchmarkUnion(b *testing.B) {
	a := makeBenchSet(benchSize)
	other := makeBenchSet(benchSize / 2)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = a.Union(other)
	}
}

func BenchmarkIntersect(b *testing.B) {
	a := makeBenchSet(benchSize)
	other := makeBenchSet(benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = a.Intersect(other)
	}
}

func BenchmarkClone(b *testing.B) {
	s := makeBenchSet(benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = s.Clone()
	}
}

func BenchmarkItems(b *testing.B) {
	s := makeBenchSet(benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = s.Items()
	}
}

func BenchmarkSeq(b *testing.B) {
	s := makeBenchSet(benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		sum := 0
		for v := range s.Seq() {
			sum += v
		}
		_ = sum
	}
}

func BenchmarkUnionDisjoint(b *testing.B) {
	a := makeBenchSet(benchSize)
	other := set.Make[int](benchSize)
	for i := range benchSize {
		other.Add(benchSize + i)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = a.Union(other)
	}
}

func BenchmarkUnionGrow(b *testing.B) {
	a := makeBenchSet(benchSize)
	other := makeBenchSet(benchSize / 2)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = a.UnionGrow(other)
	}
}

func BenchmarkUnionGrowDisjoint(b *testing.B) {
	a := makeBenchSet(benchSize)
	other := set.Make[int](benchSize)
	for i := range benchSize {
		other.Add(benchSize + i)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = a.UnionGrow(other)
	}
}
