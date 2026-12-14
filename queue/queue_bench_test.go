package queue_test

import (
	"testing"

	"go.krafteer.com/adventutil/queue"
)

// benchSize matches the other package benchmarks (140x140 cells).
const benchSize = 19600

func makeBenchQueue(n int) *queue.Queue[int] {
	q := queue.Make[int](n)
	for i := range n {
		q.Push(i)
	}
	return q
}

func makeBenchDeque(n int) *queue.Deque[int] {
	d := queue.MakeDeque[int](n)
	for i := range n {
		d.PushBack(i)
	}
	return d
}

func BenchmarkQueuePush(b *testing.B) {
	q := queue.Make[int](benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		q.Push(b.N % benchSize)
	}
}

func BenchmarkQueuePushPop(b *testing.B) {
	q := makeBenchQueue(benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		q.Push(b.N % benchSize)
		q.Pop()
	}
}

func BenchmarkQueueDrain(b *testing.B) {
	q := makeBenchQueue(benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		b.StopTimer()
		q = makeBenchQueue(benchSize)
		b.StartTimer()
		for !q.IsEmpty() {
			q.MustPop()
		}
	}
}

func BenchmarkQueuePeek(b *testing.B) {
	q := makeBenchQueue(benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _ = q.Peek()
	}
}

func BenchmarkQueueSeq(b *testing.B) {
	q := makeBenchQueue(benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		sum := 0
		for v := range q.Seq() {
			sum += v
		}
		_ = sum
	}
}

func BenchmarkDequePushFront(b *testing.B) {
	d := queue.MakeDeque[int](benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		d.PushFront(b.N % benchSize)
	}
}

func BenchmarkDequePopFrontPushBack(b *testing.B) {
	d := makeBenchDeque(benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		d.PushBack(b.N % benchSize)
		d.PopFront()
	}
}
