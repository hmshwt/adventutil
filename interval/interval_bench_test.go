package interval_test

import (
	"testing"

	"go.krafteer.com/adventutil/interval"
)

// spansFor builds n disjoint spans of length 3 with two-value gaps between
// them, the whole chain shifted by offset. Different offsets make chains
// interleave (union), touch at endpoints (intersect), or cut ends
// (difference).
func spansFor(n, offset int) []interval.Span[int] {
	out := make([]interval.Span[int], n)
	for i := range out {
		lo := i*5 + offset
		out[i] = interval.Span[int]{lo, lo + 2}
	}
	return out
}

const benchSpans = 10000

func BenchmarkUnion(b *testing.B) {
	a := interval.New(spansFor(benchSpans, 0)...)
	o := interval.New(spansFor(benchSpans, 4)...)
	b.ReportAllocs()
	for b.Loop() {
		u := a.Union(o)
		if u.Len() == 0 {
			b.Fatal("empty union")
		}
	}
}

func BenchmarkIntersect(b *testing.B) {
	a := interval.New(spansFor(benchSpans, 0)...)
	o := interval.New(spansFor(benchSpans, 2)...)
	b.ReportAllocs()
	for b.Loop() {
		ix := a.Intersect(o)
		if ix.Len() == 0 {
			b.Fatal("empty intersection")
		}
	}
}

func BenchmarkDifference(b *testing.B) {
	a := interval.New(spansFor(benchSpans, 0)...)
	o := interval.New(spansFor(benchSpans, 2)...)
	b.ReportAllocs()
	for b.Loop() {
		df := a.Difference(o)
		if df.Len() == 0 {
			b.Fatal("empty difference")
		}
	}
}

func BenchmarkSymmetricDifference(b *testing.B) {
	a := interval.New(spansFor(benchSpans/2, 0)...)
	o := interval.New(spansFor(benchSpans/2, 1)...)
	b.ReportAllocs()
	for b.Loop() {
		sd := a.SymmetricDifference(o)
		if sd.Len() == 0 {
			b.Fatal("empty symmetric difference")
		}
	}
}

func BenchmarkContains(b *testing.B) {
	r := interval.New(spansFor(benchSpans, 0)...)
	b.ReportAllocs()
	for b.Loop() {
		for v := 1; v < 1000; v += 3 {
			r.Contains(v)
		}
	}
}

func BenchmarkAddGrowing(b *testing.B) {
	spans := spansFor(1000, 0)
	b.ReportAllocs()
	for b.Loop() {
		r := interval.Make[int](0)
		for _, s := range spans {
			r.Add(s)
		}
		if len(r.Spans()) != len(spans) {
			b.Fatal("unexpected span count")
		}
	}
}

func BenchmarkLen(b *testing.B) {
	r := interval.New(spansFor(benchSpans, 0)...)
	b.ReportAllocs()
	for b.Loop() {
		if r.Len() == 0 {
			b.Fatal("empty")
		}
	}
}

func BenchmarkRemove(b *testing.B) {
	spans := spansFor(benchSpans, 0)
	r := interval.New(spans...)
	mid := spans[len(spans)/2]
	b.ReportAllocs()
	for b.Loop() {
		x := r.Clone()
		x.Remove(mid)
		if x.Len() >= r.Len() {
			b.Fatal("remove did nothing")
		}
	}
}
