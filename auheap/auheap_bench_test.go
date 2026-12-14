package auheap_test

import (
	"cmp"
	"testing"

	"go.krafteer.com/adventutil/auheap"
)

// benchSize matches the other package benchmarks (140x140 cells).
const benchSize = 19600

func makeBenchHeap(n int) *auheap.Heap[int] {
	h := auheap.MakeMin(n, cmp.Compare[int])
	for i := range n {
		h.Push(i)
	}
	return h
}

func BenchmarkHeapNewMin(b *testing.B) {
	items := make([]int, benchSize)
	for i := range items {
		items[i] = (i * 7919) % benchSize
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = auheap.NewMin(cmp.Compare[int], items...)
	}
}

func BenchmarkHeapPush(b *testing.B) {
	h := auheap.MakeMin(benchSize, cmp.Compare[int])

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		h.Push(b.N % benchSize)
	}
}

func BenchmarkHeapPopPush(b *testing.B) {
	h := makeBenchHeap(benchSize * 2)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		h.Push(b.N % benchSize)
		h.Pop()
	}
}

func BenchmarkHeapPeek(b *testing.B) {
	h := makeBenchHeap(benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _ = h.Peek()
	}
}

func BenchmarkHeapDrain(b *testing.B) {
	h := makeBenchHeap(benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		b.StopTimer()
		h = makeBenchHeap(benchSize)
		b.StartTimer()
		for v := range h.Drain() {
			_ = v
		}
	}
}
