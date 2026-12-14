package walk_test

import (
	"testing"

	"go.krafteer.com/adventutil/walk"
)

// chainKids builds a linear chain: 0 -> 1 -> ... -> size-1 -> (nothing).
func chainKids(size int) func(n int) []int {
	return func(n int) []int {
		if n+1 < size {
			return []int{n + 1}
		}
		return nil
	}
}

// treeKidsFor builds a complete binary tree of size nodes (rounded down to
// a full level).
func treeKidsFor(size int) func(n int) []int {
	return func(n int) []int {
		left, right := 2*n+1, 2*n+2
		switch {
		case right < size:
			return []int{left, right}
		case left < size:
			return []int{left}
		default:
			return nil
		}
	}
}

func BenchmarkEvaluateChain(b *testing.B) {
	const size = 19600
	kids := chainKids(size)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		v, err := walk.Evaluate(0, kids, func(n int, vals []int) int {
			if len(vals) == 0 {
				return 1
			}
			return vals[0] + 1
		})
		if err != nil || v != size {
			b.Fatalf("expected %d, got %d, %v", size, v, err)
		}
	}
}

func BenchmarkPostBalancedTree(b *testing.B) {
	const size = 16383 // full tree of depth 13
	kids := treeKidsFor(size)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		count := 0
		err := walk.Post([]int{0}, kids, func(int) { count++ })
		if err != nil || count != size {
			b.Fatalf("expected %d visits, got %d, %v", size, count, err)
		}
	}
}

func BenchmarkTopoChain(b *testing.B) {
	const size = 19600
	kids := chainKids(size)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		order, err := walk.Topo([]int{0}, kids)
		if err != nil || len(order) != size {
			b.Fatalf("expected %d nodes, got %d, %v", size, len(order), err)
		}
	}
}
