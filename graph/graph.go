// Package graph provides generic BFS, DFS, Dijkstra, and A* searches so
// puzzle code only describes the domain, never the loop mechanics.
//
// Every search asks three questions about the puzzle; answer them and the
// library owns the frontier, the visited set, and every classic pitfall
// (visited marked at enqueue time, stale frontier entries skipped, the start
// state counted):
//
//   - What is a state? Any comparable value: grid.Point, a struct{pos, dir},
//     a bitmask int, a string key.
//
//   - When am I done? A goal predicate, or nil to explore everything.
//
//   - What moves exist? An expand callback that calls add once per edge.
//
//     res := graph.Dijkstra(start, goalAt, func(from grid.Point, add func(grid.Point, int)) {
//     for _, d := range grid.CardinalDirs() {
//     to := from.Move(d)
//     if g.IsInside(to) && g.Is(to, '.') {
//     add(to, 1)
//     }
//     }
//     })
//     if res.Found {
//     return res.Dist[res.Goal] // or res.Path(res.Goal)
//     }
//
// The frontier machinery composes the library's own structures: Queue for
// BFS, Stack and Set for DFS, and a boxing-free internal frontier heap for
// Dijkstra/A* (auheap's public API would pay one interface-box allocation
// per push and pop, which multiplies by every state visited).
package graph

import (
	"slices"

	"go.krafteer.com/adventutil/queue"
	"go.krafteer.com/adventutil/set"
	"go.krafteer.com/adventutil/stack"
)

// Result carries everything a search learned about the graph.
//
// Dist is nil for DFS: DFS order is not shortest-path order, so pretending
// otherwise would only invite bugs. Prev, Order, Path, and Reached work for
// every algorithm. Dist and Path are proven shortest only for settled
// states — every reached state when the search ran to exhaustion, but only
// states already popped when a goal predicate stopped the search early;
// frontier states still waiting carry the best distance known so far.
type Result[S comparable] struct {
	Dist  map[S]int // best distance per reached state, start = 0; nil for DFS
	Prev  map[S]S   // predecessor per reached state; start has no entry
	Order []S       // states in visit (pop) order
	Found bool      // true when a goal predicate was set and reached
	Goal  S         // the state that satisfied the goal; valid only when Found

	start S
}

// Reached reports whether the search ever reached to, including the start
// state.
func (r *Result[S]) Reached(to S) bool {
	if to == r.start {
		return true
	}
	_, ok := r.Prev[to]
	return ok
}

// Path returns the route start..to inclusive, or nil when to was never
// reached. For BFS/Dijkstra/A* this is a shortest path whenever to's
// distance is final: always when the search ran to exhaustion, only for
// already-popped states when a goal stopped it early (see Result). For DFS
// it is the tree path, not necessarily the shortest one.
func (r *Result[S]) Path(to S) []S {
	if !r.Reached(to) {
		return nil
	}
	var path []S
	for cur := to; ; {
		path = append(path, cur)
		if cur == r.start {
			break
		}
		cur = r.Prev[cur]
	}
	slices.Reverse(path)
	return path
}

// BFS runs a breadth-first search from start: every edge costs one, so Dist
// holds unweighted shortest distances. Visited is marked when states are
// enqueued, so no state is ever expanded twice.
//
// goal, when non-nil, stops the search as soon as a popped state satisfies
// it; nil explores the whole reachable graph.
func BFS[S comparable](start S, goal func(S) bool, expand func(from S, add func(to S))) *Result[S] {
	r := &Result[S]{Dist: map[S]int{start: 0}, Prev: make(map[S]S), start: start}
	q := queue.New(start)
	var cur S
	curDist := 0
	add := func(to S) {
		if _, seen := r.Dist[to]; !seen {
			r.Dist[to] = curDist + 1
			r.Prev[to] = cur
			q.Push(to)
		}
	}
	for !q.IsEmpty() {
		cur = q.MustPop()
		curDist = r.Dist[cur]
		r.Order = append(r.Order, cur)
		if goal != nil && goal(cur) {
			r.Found, r.Goal = true, cur
			break
		}
		expand(cur, add)
	}
	return r
}

// Dijkstra runs a shortest-path search with non-negative edge costs
// (negative costs are an unchecked precondition violation, like Pos's index
// bounds). The frontier heap may hold several entries per state; entries
// superseded by a better distance are recognized and skipped on pop.
//
// goal, when non-nil, stops the search once a popped state satisfies it; a
// popped state's distance is final, so this is the only correct check time.
// nil explores the whole reachable graph.
func Dijkstra[S comparable](start S, goal func(S) bool, expand func(from S, add func(to S, cost int))) *Result[S] {
	return weightedSearch(start, goal, expand, func(_ S, g int) int { return g })
}

// AStar runs Dijkstra's algorithm with a heuristic: the frontier is ordered
// by g + h(s) instead of g alone. For optimal results h must be admissible
// (never overestimate the remaining cost); an inadmissible h still terminates
// but may return larger-than-optimal distances.
//
// goal, when non-nil, stops the search once a popped state satisfies it; nil
// explores the whole reachable graph.
func AStar[S comparable](start S, goal func(S) bool, h func(S) int, expand func(from S, add func(to S, cost int))) *Result[S] {
	return weightedSearch(start, goal, expand, func(s S, g int) int { return g + h(s) })
}

// fpnode is one frontier entry: the state, its distance from start, and the
// priority the heap orders by (g for Dijkstra, g+h for A*).
type fpnode[S comparable] struct {
	s S
	g int
	p int
}

// frontier is a typed binary min-heap of fpnode ordered by p. It exists so
// the search loop pays no interface boxing: auheap's public API crosses
// container/heap's any boundary, which costs one allocation per push and
// per pop, and weighted searches push and pop once per state.
type frontier[S comparable] struct {
	nodes []fpnode[S]
}

func (f *frontier[S]) isEmpty() bool { return len(f.nodes) == 0 }

func (f *frontier[S]) push(n fpnode[S]) {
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

func (f *frontier[S]) pop() fpnode[S] {
	top := f.nodes[0]
	last := len(f.nodes) - 1
	f.nodes[0] = f.nodes[last]
	f.nodes[last] = fpnode[S]{}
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

func weightedSearch[S comparable](start S, goal func(S) bool, expand func(from S, add func(to S, cost int)), prio func(s S, g int) int) *Result[S] {
	r := &Result[S]{Dist: map[S]int{start: 0}, Prev: make(map[S]S), start: start}
	f := frontier[S]{}
	f.push(fpnode[S]{s: start})
	var cur S
	curG := 0
	add := func(to S, cost int) {
		ng := curG + cost
		if old, seen := r.Dist[to]; !seen || ng < old {
			r.Dist[to] = ng
			r.Prev[to] = cur
			f.push(fpnode[S]{s: to, g: ng, p: prio(to, ng)})
		}
	}
	for !f.isEmpty() {
		n := f.pop()
		if n.g > r.Dist[n.s] {
			continue
		}
		cur, curG = n.s, n.g
		r.Order = append(r.Order, cur)
		if goal != nil && goal(cur) {
			r.Found, r.Goal = true, cur
			break
		}
		expand(cur, add)
	}
	return r
}

// DFS runs a depth-first search from start: an iterative preorder walk with
// a globally shared visited set, so every state is expanded at most once
// regardless of cycles. Dist stays nil (DFS order carries no distance
// meaning); Prev/Path describe the search tree. Neighbor visit order is
// stack order: of the states added by one expand call, the last added is
// visited first.
//
// goal, when non-nil, stops the search once a popped state satisfies it; nil
// explores the whole reachable graph.
func DFS[S comparable](start S, goal func(S) bool, expand func(from S, add func(to S))) *Result[S] {
	r := &Result[S]{Prev: make(map[S]S), start: start}
	visited := set.New(start)
	st := stack.New(start)
	var cur S
	add := func(to S) {
		if !visited.Has(to) {
			visited.Add(to)
			r.Prev[to] = cur
			st.Push(to)
		}
	}
	for !st.IsEmpty() {
		cur = st.MustPop()
		r.Order = append(r.Order, cur)
		if goal != nil && goal(cur) {
			r.Found, r.Goal = true, cur
			break
		}
		expand(cur, add)
	}
	return r
}
