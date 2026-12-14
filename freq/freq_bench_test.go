package freq_test

import (
	"slices"
	"testing"

	"go.krafteer.com/adventutil/freq"
)

// benchSize matches the other package benchmarks (140x140 cells).
const benchSize = 19600

func makeBenchData() []int {
	data := make([]int, benchSize)
	for i := range data {
		data[i] = (i * 7919) % 512
	}
	return data
}

func BenchmarkCount(b *testing.B) {
	data := makeBenchData()

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = freq.Count(data)
	}
}

// TwoDistinctBytes is the AoC-common shape: a large input over a tiny
// alphabet. Presizing to the input length used to cost ~591KB here.
func BenchmarkCountTwoDistinctBytes(b *testing.B) {
	data := make([]byte, benchSize)
	for i := range data {
		if i%2 == 0 {
			data[i] = 'a'
		} else {
			data[i] = 'b'
		}
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = freq.Count(data)
	}
}

func BenchmarkCountSeq(b *testing.B) {
	data := makeBenchData()

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = freq.CountSeq(slices.Values(data))
	}
}

func BenchmarkMaxNoSkip(b *testing.B) {
	counts := freq.Count(makeBenchData())

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _ = freq.Max(counts)
	}
}

func BenchmarkMaxWithSkip(b *testing.B) {
	counts := freq.Count(makeBenchData())

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _ = freq.Max(counts, 0, 1, 2)
	}
}
