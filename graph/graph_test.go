package graph_test

import (
	"slices"
	"testing"

	"go.krafteer.com/adventutil/graph"
	"go.krafteer.com/adventutil/grid"
)

// maze is a 3x3 grid with a blocked center:
//
//	...
//	.#.
//	...
var maze, _ = grid.FromRawStrings([]string{"...", ".#.", "..."})

func mazeExpand(from grid.Point, add func(grid.Point)) {
	for _, d := range grid.CardinalDirs() {
		to := from.Move(d)
		if maze.IsInside(to) && maze.Is(to, '.') {
			add(to)
		}
	}
}

func TestBFSOnMaze(t *testing.T) {
	res := graph.BFS(grid.Point{Row: 0, Col: 0}, nil, mazeExpand)

	wantDist := map[grid.Point]int{
		{Row: 0, Col: 0}: 0,
		{Row: 0, Col: 1}: 1,
		{Row: 1, Col: 0}: 1,
		{Row: 0, Col: 2}: 2,
		{Row: 2, Col: 0}: 2,
		{Row: 1, Col: 2}: 3,
		{Row: 2, Col: 1}: 3,
		{Row: 2, Col: 2}: 4,
	}
	if len(res.Dist) != len(wantDist) {
		t.Fatalf("expected %d reached states, got %d", len(wantDist), len(res.Dist))
	}
	for p, d := range wantDist {
		if res.Dist[p] != d {
			t.Fatalf("expected dist %d at %v, got %d", d, p, res.Dist[p])
		}
	}
	if res.Found {
		t.Fatal("expected no goal to mean Found false")
	}

	path := res.Path(grid.Point{Row: 2, Col: 2})
	if len(path) != 5 || path[0] != (grid.Point{Row: 0, Col: 0}) || path[4] != (grid.Point{Row: 2, Col: 2}) {
		t.Fatalf("unexpected path: %v", path)
	}
	for i := 1; i < len(path); i++ {
		if manhattan(path[i-1], path[i]) != 1 {
			t.Fatalf("path jumps between %v and %v", path[i-1], path[i])
		}
	}
}

func TestBFSStartCountedAndUnreachable(t *testing.T) {
	res := graph.BFS(grid.Point{Row: 0, Col: 0}, nil, mazeExpand)
	if res.Dist[grid.Point{Row: 0, Col: 0}] != 0 {
		t.Fatal("expected start at distance 0")
	}
	if !res.Reached(grid.Point{Row: 0, Col: 0}) {
		t.Fatal("expected start to count as reached")
	}
	if !slices.Equal(res.Path(grid.Point{Row: 0, Col: 0}), []grid.Point{{Row: 0, Col: 0}}) {
		t.Fatalf("expected trivial path to start, got %v", res.Path(grid.Point{Row: 0, Col: 0}))
	}

	// The blocked center is never reached.
	blocked := grid.Point{Row: 1, Col: 1}
	if res.Reached(blocked) {
		t.Fatal("expected blocked center to be unreachable")
	}
	if res.Path(blocked) != nil {
		t.Fatalf("expected nil path for unreachable state, got %v", res.Path(blocked))
	}
}

func TestBFSGoalStopsAtPop(t *testing.T) {
	goal := grid.Point{Row: 1, Col: 2}
	res := graph.BFS(grid.Point{Row: 0, Col: 0}, func(p grid.Point) bool { return p == goal }, mazeExpand)

	if !res.Found || res.Goal != goal {
		t.Fatalf("expected goal found, got %v, %v", res.Found, res.Goal)
	}
	if res.Dist[goal] != 3 {
		t.Fatalf("expected goal at distance 3, got %d", res.Dist[goal])
	}
	if len(res.Order) != 6 {
		t.Fatalf("expected search to stop at the 6th pop, got %d", len(res.Order))
	}
}

func TestDijkstraImprovement(t *testing.T) {
	// A diamond where the edge listed first (0->1, cost 10) loses to the
	// two-hop path 0->2->1 (cost 3). The frontier must handle the
	// superseded entry.
	edges := map[int][]struct {
		to   int
		cost int
	}{
		0: {{1, 10}, {2, 1}},
		1: {{3, 0}},
		2: {{1, 2}},
	}
	expand := func(from int, add func(int, int)) {
		for _, e := range edges[from] {
			add(e.to, e.cost)
		}
	}

	res := graph.Dijkstra(0, nil, expand)
	want := map[int]int{0: 0, 1: 3, 2: 1, 3: 3}
	for s, d := range want {
		if res.Dist[s] != d {
			t.Fatalf("expected dist %d at %d, got %d", d, s, res.Dist[s])
		}
	}
	if got := res.Path(3); !slices.Equal(got, []int{0, 2, 1, 3}) {
		t.Fatalf("expected path through the cheap hop, got %v", got)
	}
}

func TestDijkstraGoalAndUnreachable(t *testing.T) {
	edges := map[int][]struct {
		to   int
		cost int
	}{
		0: {{1, 1}, {2, 5}},
		1: {{2, 1}, {3, 7}},
		2: {{4, 2}},
	}
	expand := func(from int, add func(int, int)) {
		for _, e := range edges[from] {
			add(e.to, e.cost)
		}
	}

	res := graph.Dijkstra(0, func(s int) bool { return s == 4 }, expand)
	if !res.Found || res.Goal != 4 || res.Dist[4] != 4 {
		t.Fatalf("expected goal 4 at distance 4, got %v %v %d", res.Found, res.Goal, res.Dist[4])
	}
	if !res.Reached(4) || res.Reached(99) {
		t.Fatal("unexpected Reached results")
	}

	island := graph.Dijkstra(9, nil, expand)
	if len(island.Order) != 1 || island.Order[0] != 9 {
		t.Fatalf("expected isolated start to visit only itself, got %v", island.Order)
	}
}

func TestAStarMatchesDijkstra(t *testing.T) {
	lineExpand := func(from int, add func(int, int)) {
		if from > 0 {
			add(from-1, 1)
		}
		if from < 20 {
			add(from+1, 1)
		}
	}
	goal := func(s int) bool { return s == 20 }

	dij := graph.Dijkstra(0, goal, lineExpand)
	manhattan := func(s int) int { return 20 - s }
	ast := graph.AStar(0, goal, manhattan, lineExpand)

	if !ast.Found || ast.Dist[20] != dij.Dist[20] {
		t.Fatalf("expected A* to find the same distance, got %d vs %d", ast.Dist[20], dij.Dist[20])
	}
	if got := ast.Path(20); !slices.Equal(got, dij.Path(20)) {
		t.Fatalf("expected identical paths, got %v vs %v", got, dij.Path(20))
	}
	if len(ast.Order) > len(dij.Order) {
		t.Fatalf("expected A* to pop fewer states, got %d vs %d", len(ast.Order), len(dij.Order))
	}
}

func TestDFSOrderAndTree(t *testing.T) {
	edges := map[int][]int{
		0: {1, 2},
		1: {3},
		2: {3},
	}
	expand := func(from int, add func(int)) {
		for _, to := range edges[from] {
			add(to)
		}
	}

	res := graph.DFS(0, nil, expand)
	if res.Dist != nil {
		t.Fatal("expected DFS Dist to stay nil")
	}
	// 0 expands 1 then 2; the stack pops 2 first, so the walk is 0,2,3,1.
	if !slices.Equal(res.Order, []int{0, 2, 3, 1}) {
		t.Fatalf("unexpected DFS order: %v", res.Order)
	}
	// 3 is reached through 2, which is not the shortest route: DFS paths are
	// tree paths by design.
	if got := res.Path(3); !slices.Equal(got, []int{0, 2, 3}) {
		t.Fatalf("unexpected DFS tree path: %v", got)
	}
	if got := res.Path(1); !slices.Equal(got, []int{0, 1}) {
		t.Fatalf("unexpected DFS tree path: %v", got)
	}
}

func TestDFSWithDirectionalStates(t *testing.T) {
	// Walk a 1x3 row rightward without ever reversing: the state is the
	// position plus heading, the classic composite key that plain Point
	// visited sets get wrong.
	type state struct {
		pos grid.Point
		dir grid.Direction
	}
	right := grid.Right
	start := state{pos: grid.Point{Row: 0, Col: 0}, dir: right}
	res := graph.DFS(start, nil, func(from state, add func(state)) {
		for _, d := range []grid.Direction{grid.Right, grid.Left} {
			if d == from.dir.Opposite() {
				continue
			}
			to := from.pos.Move(d)
			if to.Col <= 2 {
				add(state{pos: to, dir: d})
			}
		}
	})

	if len(res.Order) != 3 {
		t.Fatalf("expected 3 directional states, got %v", res.Order)
	}
	last := res.Order[2]
	if last.pos.Col != 2 || last.dir != right {
		t.Fatalf("expected to arrive heading right, got %v", last)
	}
}

func TestGridComposition(t *testing.T) {
	// The package doc's worked example, end to end: Dijkstra over maze cells
	// with unit costs must match BFS exactly.
	start := grid.Point{Row: 0, Col: 0}
	dij := graph.Dijkstra(start, nil, func(from grid.Point, add func(grid.Point, int)) {
		mazeExpand(from, func(to grid.Point) { add(to, 1) })
	})
	bfs := graph.BFS(start, nil, mazeExpand)

	for p := range bfs.Dist {
		if dij.Dist[p] != bfs.Dist[p] {
			t.Fatalf("dist mismatch at %v: %d vs %d", p, dij.Dist[p], bfs.Dist[p])
		}
	}
	if len(dij.Dist) != len(bfs.Dist) {
		t.Fatal("expected identical reach sets")
	}
}

func manhattan(a, b grid.Point) int {
	dr := a.Row - b.Row
	if dr < 0 {
		dr = -dr
	}
	dc := a.Col - b.Col
	if dc < 0 {
		dc = -dc
	}
	return dr + dc
}
