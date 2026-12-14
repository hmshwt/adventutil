package main

import (
	"go.krafteer.com/adventutil/grid"
)

// dirIndex maps the four cardinal directions (the only states a 90-degree
// turning guard can hold) onto 0..3 for (position, direction) state keys.
func dirIndex(d grid.Direction) int {
	switch d {
	case grid.Top:
		return 0
	case grid.Right:
		return 1
	case grid.Bottom:
		return 2
	default:
		return 3
	}
}

// walk simulates the guard from start facing dir until she leaves the grid
// or repeats a (position, direction) state. The returned slice marks every
// position she stands on. If state is non-nil it records visited states and
// reports a loop on repeat; pass a zeroed rows*cols*4 slice per run.
func walk(g *grid.Grid[byte], start grid.Point, dir grid.Direction, state []bool) (visited []bool, loop bool) {
	visited = make([]bool, g.Rows()*g.Cols())
	visited[g.Idx(start)] = true
	p := start
	for {
		if state != nil {
			key := g.Idx(p)*4 + dirIndex(dir)
			if state[key] {
				return visited, true
			}
			state[key] = true
		}
		next := p.Move(dir)
		if g.IsOutside(next) {
			return visited, false
		}
		if g.Is(next, '#') {
			dir = dir.TurnRight()
			continue
		}
		p = next
		visited[g.Idx(p)] = true
	}
}

// countGuardPositions solves part one: distinct positions on the patrol path
// including the start, before the guard leaves the map.
func countGuardPositions(g *grid.Grid[byte]) int {
	start, _ := g.Find('^')
	dir, _ := grid.ParseDirection('^')
	visited, _ := walk(g, start, dir, nil)
	count := 0
	for _, onPath := range visited {
		if onPath {
			count++
		}
	}
	return count
}

// countLoopObstructions solves part two: positions where a single new
// obstruction makes the guard loop forever. Only cells on the original
// patrol path can change her route, so every other cell is skipped; the
// start cell is excluded by the puzzle rules.
func countLoopObstructions(g *grid.Grid[byte]) int {
	start, _ := g.Find('^')
	dir, _ := grid.ParseDirection('^')
	path, _ := walk(g, start, dir, nil)
	startIdx := g.Idx(start)

	state := make([]bool, g.Rows()*g.Cols()*4)
	count := 0
	for idx, onPath := range path {
		if !onPath || idx == startIdx {
			continue
		}
		p := g.Pos(idx)
		g.Set(p, '#')
		clear(state)
		_, loop := walk(g, start, dir, state)
		g.Set(p, '.')
		if loop {
			count++
		}
	}
	return count
}
