package graph_test

import (
	"testing"

	"go.krafteer.com/adventutil/graph"
)

// The benchmarks measure the library with natural expand callbacks: one
// static closure per search, one add call per edge, nothing allocated inside
// the expand body.
const benchSize = 140

func bfsExpandFor(size int) func(from [2]int, add func(to [2]int)) {
	return func(from [2]int, add func(to [2]int)) {
		if from[0] > 0 {
			add([2]int{from[0] - 1, from[1]})
		}
		if from[0] < size-1 {
			add([2]int{from[0] + 1, from[1]})
		}
		if from[1] > 0 {
			add([2]int{from[0], from[1] - 1})
		}
		if from[1] < size-1 {
			add([2]int{from[0], from[1] + 1})
		}
	}
}

func weightedExpandFor(size int) func(from [2]int, add func(to [2]int, cost int)) {
	return func(from [2]int, add func(to [2]int, cost int)) {
		if from[0] > 0 {
			add([2]int{from[0] - 1, from[1]}, 1)
		}
		if from[0] < size-1 {
			add([2]int{from[0] + 1, from[1]}, 1)
		}
		if from[1] > 0 {
			add([2]int{from[0], from[1] - 1}, 1)
		}
		if from[1] < size-1 {
			add([2]int{from[0], from[1] + 1}, 1)
		}
	}
}

func BenchmarkBFSExhaustive(b *testing.B) {
	start := [2]int{benchSize / 2, benchSize / 2}
	expand := bfsExpandFor(benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		res := graph.BFS(start, nil, expand)
		if len(res.Dist) != benchSize*benchSize {
			b.Fatalf("expected full flood, got %d states", len(res.Dist))
		}
	}
}

func BenchmarkDijkstraExhaustive(b *testing.B) {
	start := [2]int{benchSize / 2, benchSize / 2}
	expand := weightedExpandFor(benchSize)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		res := graph.Dijkstra(start, nil, expand)
		if len(res.Dist) != benchSize*benchSize {
			b.Fatalf("expected full flood, got %d states", len(res.Dist))
		}
	}
}

func BenchmarkAStarToCorner(b *testing.B) {
	start := [2]int{benchSize / 2, benchSize / 2}
	goal := [2]int{benchSize - 1, benchSize - 1}
	expand := weightedExpandFor(benchSize)
	manhattan := func(s [2]int) int {
		return (goal[0] - s[0]) + (goal[1] - s[1])
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		res := graph.AStar(start, func(s [2]int) bool { return s == goal }, manhattan, expand)
		if !res.Found {
			b.Fatal("expected goal found")
		}
	}
}
