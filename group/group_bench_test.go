package group_test

import (
	"iter"
	"slices"
	"testing"

	"go.krafteer.com/adventutil/group"
	"go.krafteer.com/adventutil/set"
)

// benchSize matches the other package benchmarks (140x140 cells).
const benchSize = 19600

func makeBenchData() []byte {
	data := make([]byte, benchSize)
	for i := range data {
		data[i] = byte((i * 7919) % 256)
	}
	return data
}

// pairsByValue yields (value, index) pairs, so the 256 distinct values become
// ~256 shared buckets of ~77 entries each: the shape multimaps exist for
// (antennas per frequency, nodes per cave).
func pairsByValue(data []byte) iter.Seq2[byte, int] {
	return func(yield func(byte, int) bool) {
		for i, v := range data {
			if !yield(v, i) {
				return
			}
		}
	}
}

// BenchmarkCollectSharedKeys measures the representative shape: ~256 shared
// buckets. It runs exactly at the hand-written plain-loop floor (same ns/op
// and allocs), so the seq plumbing adds no overhead.
func BenchmarkCollectSharedKeys(b *testing.B) {
	data := makeBenchData()

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = group.Collect(pairsByValue(data))
	}
}

// BenchmarkCollectUniqueKeys measures the degenerate shape: grouping by
// slice index gives one value per key, costing ~1 alloc per bucket (the
// bucket itself). Documented as the shape's floor, not library overhead.
func BenchmarkCollectUniqueKeys(b *testing.B) {
	data := makeBenchData()

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = group.Collect(slices.All(data))
	}
}

// BenchmarkBySetSharedKeys measures ~256 buckets of ~77 unique values.
// Per bucket: set.New's struct and map, then the bucket map's own growth.
func BenchmarkBySetSharedKeys(b *testing.B) {
	data := makeBenchData()

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = group.BySet(pairsByValue(data))
	}
}

// BenchmarkBySetUniqueKeys measures the degenerate one-value-per-key shape:
// ~3 allocs per key (Set struct, bucket map, first insert), which is the
// construction floor for map[K]*set.Set[V].
func BenchmarkBySetUniqueKeys(b *testing.B) {
	data := makeBenchData()

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = group.BySet(slices.All(data))
	}
}

func BenchmarkSteadyStateAddRemove(b *testing.B) {
	m := map[byte][]int{'a': {1, 2, 3, 4}}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		group.Add(m, 'a', 5)
		group.Remove(m, 'a', 5)
	}
}

func BenchmarkSteadyStateAddSetRemoveSet(b *testing.B) {
	m := make(map[byte]*set.Set[int])
	for i := range 8 {
		group.AddSet(m, 'a', i)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		group.RemoveSet(m, 'a', 9)
		group.AddSet(m, 'a', 9)
	}
}
