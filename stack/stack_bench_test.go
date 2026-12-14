package stack_test

import (
	"testing"

	"go.krafteer.com/adventutil/stack"
)

// benchSize matches the grid benchmarks (140x140 cells).
const benchSize = 19600

func makeBenchStack(n int) *stack.Stack[int] {
	s := stack.Make[int](n)
	for i := range n {
		s.Push(i)
	}
	return s
}

func BenchmarkNew(b *testing.B) {
	items := make([]int, benchSize)
	for i := range items {
		items[i] = i
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = stack.New(items...)
	}
}

func BenchmarkPushOne(b *testing.B) {
	s := stack.Make[int](benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		s.Push(b.N % benchSize)
	}
}

func BenchmarkPushMany(b *testing.B) {
	items := make([]int, benchSize)
	for i := range items {
		items[i] = i
	}
	s := stack.Make[int](benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		s.Push(items...)
	}
}

func BenchmarkPopOne(b *testing.B) {
	s := makeBenchStack(benchSize * 2)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		s.Push(b.N % benchSize)
		s.Pop()
	}
}

func BenchmarkDrain(b *testing.B) {
	s := makeBenchStack(benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		b.StopTimer()
		s = makeBenchStack(benchSize)
		b.StartTimer()
		for !s.IsEmpty() {
			s.MustPop()
		}
	}
}

func BenchmarkPeek(b *testing.B) {
	s := makeBenchStack(benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _ = s.Peek()
	}
}

func BenchmarkSeq(b *testing.B) {
	s := makeBenchStack(benchSize)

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
