package codegenprobe_test

import (
	"testing"

	"go.krafteer.com/adventutil/graph"
	"go.krafteer.com/adventutil/queue"
)

// Benchmarks for the codegen probe: the library call against the mono and
// baked rewrites described in the package doc.

// benchSize and the expand builders mirror graph_bench_test.go so the probe
// stays self-contained in its own module.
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

type pfnode struct {
	s [2]int
	g int
	p int
}

type pfrontier struct{ nodes []pfnode }

func (f *pfrontier) isEmpty() bool { return len(f.nodes) == 0 }

func (f *pfrontier) push(n pfnode) {
	f.nodes = append(f.nodes, n)
	i := len(f.nodes) - 1
	for i > 0 {
		parent := (i - 1) / 2
		if f.nodes[parent].p <= f.nodes[i].p {
			break
		}
		f.nodes[parent], f.nodes[i] = f.nodes[i], f.nodes[parent]
		i = parent
	}
}

func (f *pfrontier) pop() pfnode {
	top := f.nodes[0]
	last := len(f.nodes) - 1
	f.nodes[0] = f.nodes[last]
	f.nodes[last] = pfnode{}
	f.nodes = f.nodes[:last]
	i := 0
	for {
		left, right := 2*i+1, 2*i+2
		smallest := i
		if left < last && f.nodes[left].p < f.nodes[smallest].p {
			smallest = left
		}
		if right < last && f.nodes[right].p < f.nodes[smallest].p {
			smallest = right
		}
		if smallest == i {
			break
		}
		f.nodes[i], f.nodes[smallest] = f.nodes[smallest], f.nodes[i]
		i = smallest
	}
	return top
}

func probeBFSMono(start [2]int, expand func(from [2]int, add func(to [2]int))) (int, [][2]int) {
	dist := map[[2]int]int{start: 0}
	prev := make(map[[2]int][2]int)
	var order [][2]int
	q := queue.New(start)
	var cur [2]int
	curDist := 0
	add := func(to [2]int) {
		if _, seen := dist[to]; !seen {
			dist[to] = curDist + 1
			prev[to] = cur
			q.Push(to)
		}
	}
	for !q.IsEmpty() {
		cur = q.MustPop()
		curDist = dist[cur]
		order = append(order, cur)
		expand(cur, add)
	}
	return len(dist), order
}

func probeBFSBaked(start [2]int, size int) (int, [][2]int) {
	dist := map[[2]int]int{start: 0}
	prev := make(map[[2]int][2]int)
	var order [][2]int
	q := queue.New(start)
	var cur [2]int
	curDist := 0
	for !q.IsEmpty() {
		cur = q.MustPop()
		curDist = dist[cur]
		order = append(order, cur)
		if cur[0] > 0 {
			to := ([2]int{cur[0] - 1, cur[1]})
			if _, seen := dist[to]; !seen {
				dist[to] = curDist + 1
				prev[to] = cur
				q.Push(to)
			}
		}
		if cur[0] < size-1 {
			to := ([2]int{cur[0] + 1, cur[1]})
			if _, seen := dist[to]; !seen {
				dist[to] = curDist + 1
				prev[to] = cur
				q.Push(to)
			}
		}
		if cur[1] > 0 {
			to := ([2]int{cur[0], cur[1] - 1})
			if _, seen := dist[to]; !seen {
				dist[to] = curDist + 1
				prev[to] = cur
				q.Push(to)
			}
		}
		if cur[1] < size-1 {
			to := ([2]int{cur[0], cur[1] + 1})
			if _, seen := dist[to]; !seen {
				dist[to] = curDist + 1
				prev[to] = cur
				q.Push(to)
			}
		}
	}
	return len(dist), order
}

func probeDijkstraMono(start [2]int, expand func(from [2]int, add func(to [2]int, cost int)), prio func(s [2]int, g int) int) (int, [][2]int) {
	dist := map[[2]int]int{start: 0}
	prev := make(map[[2]int][2]int)
	var order [][2]int
	f := pfrontier{}
	f.push(pfnode{s: start})
	var cur [2]int
	curG := 0
	add := func(to [2]int, cost int) {
		ng := curG + cost
		if old, seen := dist[to]; !seen || ng < old {
			dist[to] = ng
			prev[to] = cur
			f.push(pfnode{s: to, g: ng, p: prio(to, ng)})
		}
	}
	for !f.isEmpty() {
		n := f.pop()
		if n.g > dist[n.s] {
			continue
		}
		cur, curG = n.s, n.g
		order = append(order, cur)
		expand(cur, add)
	}
	return len(dist), order
}

func probeDijkstraBaked(start [2]int, size int) (int, [][2]int) {
	dist := map[[2]int]int{start: 0}
	prev := make(map[[2]int][2]int)
	var order [][2]int
	f := pfrontier{}
	f.push(pfnode{s: start})
	var cur [2]int
	curG := 0
	for !f.isEmpty() {
		n := f.pop()
		if n.g > dist[n.s] {
			continue
		}
		cur, curG = n.s, n.g
		order = append(order, cur)
		if cur[0] > 0 {
			to := ([2]int{cur[0] - 1, cur[1]})
			ng := curG + 1
			if old, seen := dist[to]; !seen || ng < old {
				dist[to] = ng
				prev[to] = cur
				f.push(pfnode{s: to, g: ng, p: ng})
			}
		}
		if cur[0] < size-1 {
			to := ([2]int{cur[0] + 1, cur[1]})
			ng := curG + 1
			if old, seen := dist[to]; !seen || ng < old {
				dist[to] = ng
				prev[to] = cur
				f.push(pfnode{s: to, g: ng, p: ng})
			}
		}
		if cur[1] > 0 {
			to := ([2]int{cur[0], cur[1] - 1})
			ng := curG + 1
			if old, seen := dist[to]; !seen || ng < old {
				dist[to] = ng
				prev[to] = cur
				f.push(pfnode{s: to, g: ng, p: ng})
			}
		}
		if cur[1] < size-1 {
			to := ([2]int{cur[0], cur[1] + 1})
			ng := curG + 1
			if old, seen := dist[to]; !seen || ng < old {
				dist[to] = ng
				prev[to] = cur
				f.push(pfnode{s: to, g: ng, p: ng})
			}
		}
	}
	return len(dist), order
}

func BenchmarkProbeBFSGeneric(b *testing.B) {
	start := [2]int{benchSize / 2, benchSize / 2}
	expand := bfsExpandFor(benchSize)
	b.ReportAllocs()
	for b.Loop() {
		res := graph.BFS(start, nil, expand)
		if len(res.Dist) != benchSize*benchSize {
			b.Fatalf("expected full flood, got %d", len(res.Dist))
		}
	}
}

func BenchmarkProbeBFSMono(b *testing.B) {
	start := [2]int{benchSize / 2, benchSize / 2}
	expand := bfsExpandFor(benchSize)
	b.ReportAllocs()
	for b.Loop() {
		n, order := probeBFSMono(start, expand)
		if n != benchSize*benchSize || len(order) != n {
			b.Fatalf("expected full flood, got %d", n)
		}
	}
}

func BenchmarkProbeBFSBaked(b *testing.B) {
	start := [2]int{benchSize / 2, benchSize / 2}
	b.ReportAllocs()
	for b.Loop() {
		n, order := probeBFSBaked(start, benchSize)
		if n != benchSize*benchSize || len(order) != n {
			b.Fatalf("expected full flood, got %d", n)
		}
	}
}

func BenchmarkProbeDijkstraGeneric(b *testing.B) {
	start := [2]int{benchSize / 2, benchSize / 2}
	expand := weightedExpandFor(benchSize)
	b.ReportAllocs()
	for b.Loop() {
		res := graph.Dijkstra(start, nil, expand)
		if len(res.Dist) != benchSize*benchSize {
			b.Fatalf("expected full flood, got %d", len(res.Dist))
		}
	}
}

func BenchmarkProbeDijkstraMono(b *testing.B) {
	start := [2]int{benchSize / 2, benchSize / 2}
	expand := weightedExpandFor(benchSize)
	b.ReportAllocs()
	for b.Loop() {
		n, order := probeDijkstraMono(start, expand, func(_ [2]int, g int) int { return g })
		if n != benchSize*benchSize || len(order) != n {
			b.Fatalf("expected full flood, got %d", n)
		}
	}
}

func BenchmarkProbeDijkstraBaked(b *testing.B) {
	start := [2]int{benchSize / 2, benchSize / 2}
	b.ReportAllocs()
	for b.Loop() {
		n, order := probeDijkstraBaked(start, benchSize)
		if n != benchSize*benchSize || len(order) != n {
			b.Fatalf("expected full flood, got %d", n)
		}
	}
}
