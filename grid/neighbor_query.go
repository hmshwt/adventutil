package grid

import (
	"fmt"
	"iter"
	"slices"
)

type Neighbor[T comparable] struct {
	Coord Point
	Dir   Direction
	Value T
	Ok    bool
}

// Cell is a lightweight fluent handle to a specific coordinate in a Grid.
type Cell[T comparable] struct {
	grid  *Grid[T]
	coord Point
}

// Cell starts a fluent query rooted at p.
func (g *Grid[T]) Cell(p Point) Cell[T] {
	return Cell[T]{grid: g, coord: p}
}

// Neighbors begins a fluent neighbor query around the cell.
// Defaults to all 8 in-bounds neighbors, clockwise, starting from Top.
func (c Cell[T]) Neighbors() NeighborQuery[T] {
	return NeighborQuery[T]{
		grid:     c.grid,
		coord:    c.coord,
		dirs:     allDirs,
		startIdx: 0,
		step:     1,
	}
}

// NeighborQuery is a fluent query over the neighbors of one cell. Filters are
// stored as typed state where possible so that building and running a query
// allocates nothing; custom Where predicates use a fixed four-slot array with
// a chained fallback.
type NeighborQuery[T comparable] struct {
	grid       *Grid[T]
	coord      Point
	dirs       []Direction
	startIdx   int
	step       int
	includeOOB bool

	eqVal T
	hasEq bool

	neVals  [4]T
	neCount int
	neExtra func(T) bool

	preds     [4]func(Neighbor[T]) bool
	predCount int
	extraPred func(Neighbor[T]) bool

	impossible bool
}

// --- Scope ---

func (q NeighborQuery[T]) Cardinals() NeighborQuery[T] {
	curDir := q.dirs[q.startIdx]
	q.dirs = cardinalDirs
	if idx := slices.Index(cardinalDirs, curDir); idx != -1 {
		q.startIdx = idx
	} else {
		q.startIdx = 0
	}
	return q
}

func (q NeighborQuery[T]) Diagonals() NeighborQuery[T] {
	curDir := q.dirs[q.startIdx]
	q.dirs = diagonalDirs
	if idx := slices.Index(diagonalDirs, curDir); idx != -1 {
		q.startIdx = idx
	} else {
		q.startIdx = 0
	}
	return q
}

// --- Starting Direction ---

// From sets the direction iteration starts at. It panics if d is not part of
// the currently active direction set (for example a diagonal after
// Cardinals), since that would otherwise silently swallow the whole query.
func (q NeighborQuery[T]) From(d Direction) NeighborQuery[T] {
	idx := slices.Index(q.dirs, d)
	if idx < 0 {
		panic(fmt.Sprintf("grid: From(%v): direction not in the active direction set", d))
	}
	q.startIdx = idx
	return q
}

func (q NeighborQuery[T]) FromTop() NeighborQuery[T]         { return q.From(Top) }
func (q NeighborQuery[T]) FromTopRight() NeighborQuery[T]    { return q.From(TopRight) }
func (q NeighborQuery[T]) FromRight() NeighborQuery[T]       { return q.From(Right) }
func (q NeighborQuery[T]) FromBottomRight() NeighborQuery[T] { return q.From(BottomRight) }
func (q NeighborQuery[T]) FromBottom() NeighborQuery[T]      { return q.From(Bottom) }
func (q NeighborQuery[T]) FromBottomLeft() NeighborQuery[T]  { return q.From(BottomLeft) }
func (q NeighborQuery[T]) FromLeft() NeighborQuery[T]        { return q.From(Left) }
func (q NeighborQuery[T]) FromTopLeft() NeighborQuery[T]     { return q.From(TopLeft) }

// Compass aliases
func (q NeighborQuery[T]) FromNorth() NeighborQuery[T] { return q.From(Top) }
func (q NeighborQuery[T]) FromEast() NeighborQuery[T]  { return q.From(Right) }
func (q NeighborQuery[T]) FromSouth() NeighborQuery[T] { return q.From(Bottom) }
func (q NeighborQuery[T]) FromWest() NeighborQuery[T]  { return q.From(Left) }

// --- Winding Order ---

func (q NeighborQuery[T]) Clockwise() NeighborQuery[T] {
	q.step = 1
	return q
}

func (q NeighborQuery[T]) CounterClockwise() NeighborQuery[T] {
	q.step = -1
	return q
}

// --- Bounds & Filters ---

// IncludeOutOfBounds yields neighbors even if their coordinates fall outside
// the grid (Ok will be false). WhereValue and WhereNotValue still exclude
// out-of-bounds neighbors, because their value is meaningless; only custom
// Where predicates see them.
func (q NeighborQuery[T]) IncludeOutOfBounds() NeighborQuery[T] {
	q.includeOOB = true
	return q
}

// Valid restricts iteration to in-bounds neighbors (enabled by default).
func (q NeighborQuery[T]) Valid() NeighborQuery[T] {
	q.includeOOB = false
	return q
}

func (q NeighborQuery[T]) Where(fn func(Neighbor[T]) bool) NeighborQuery[T] {
	if fn == nil {
		return q
	}
	if q.predCount < len(q.preds) {
		q.preds[q.predCount] = fn
		q.predCount++
	} else if q.extraPred == nil {
		q.extraPred = fn
	} else {
		prev := q.extraPred
		q.extraPred = func(nb Neighbor[T]) bool { return prev(nb) && fn(nb) }
	}
	return q
}

// WhereValue restricts the query to in-bounds neighbors equal to val. Multiple
// WhereValue calls combine; contradictory values filter everything out.
func (q NeighborQuery[T]) WhereValue(val T) NeighborQuery[T] {
	switch {
	case !q.hasEq:
		q.hasEq = true
		q.eqVal = val
		if q.neContains(val) {
			q.impossible = true
		}
	case q.eqVal != val:
		q.impossible = true
	}
	return q
}

// WhereNotValue excludes in-bounds neighbors equal to val (out-of-bounds
// neighbors are excluded as well). Multiple calls combine; a value both
// required (WhereValue) and excluded filters everything out.
func (q NeighborQuery[T]) WhereNotValue(val T) NeighborQuery[T] {
	if q.hasEq {
		if q.eqVal == val {
			q.impossible = true
		}
		return q
	}
	if q.neCount < len(q.neVals) {
		if !slices.Contains(q.neVals[:q.neCount], val) {
			q.neVals[q.neCount] = val
			q.neCount++
		}
		return q
	}
	if q.neExtra == nil {
		q.neExtra = func(v T) bool { return v != val }
		return q
	}
	prev := q.neExtra
	q.neExtra = func(v T) bool { return prev(v) && v != val }
	return q
}

func (q NeighborQuery[T]) neContains(val T) bool {
	return slices.Contains(q.neVals[:q.neCount], val)
}

func (q NeighborQuery[T]) hasFilters() bool {
	return q.impossible || q.hasEq || q.neCount > 0 || q.neExtra != nil ||
		q.predCount > 0 || q.extraPred != nil
}

func (q *NeighborQuery[T]) matches(nb Neighbor[T]) bool {
	if q.impossible {
		return false
	}
	if q.hasEq && (!nb.Ok || nb.Value != q.eqVal) {
		return false
	}
	if q.neCount > 0 || q.neExtra != nil {
		if !nb.Ok {
			return false
		}
		for i := range q.neCount {
			if nb.Value == q.neVals[i] {
				return false
			}
		}
		if q.neExtra != nil && !q.neExtra(nb.Value) {
			return false
		}
	}
	return applyPreds(&q.preds, q.predCount, q.extraPred, nb)
}

// --- Terminals ---

func (q NeighborQuery[T]) All() iter.Seq[Neighbor[T]] {
	return func(yield func(Neighbor[T]) bool) {
		if q.grid == nil || q.startIdx < 0 {
			return
		}

		count := len(q.dirs)
		idx := q.startIdx
		for range count {
			dir := q.dirs[idx]
			idx += q.step
			if idx >= count {
				idx -= count
			} else if idx < 0 {
				idx += count
			}

			target := q.coord.Move(dir)
			val, ok := q.grid.At(target)
			if !ok && !q.includeOOB {
				continue
			}

			nb := Neighbor[T]{Coord: target, Dir: dir, Value: val, Ok: ok}
			if q.hasFilters() && !q.matches(nb) {
				continue
			}

			if !yield(nb) {
				return
			}
		}
	}
}

// Collect materializes the matching neighbors into a slice, pre-sized to the
// direction count.
func (q NeighborQuery[T]) Collect() []Neighbor[T] {
	var out []Neighbor[T]
	if q.grid != nil {
		out = make([]Neighbor[T], 0, len(q.dirs))
	}
	return slices.AppendSeq(out, q.All())
}

// Coords materializes the coordinates of the matching neighbors, pre-sized to
// the direction count.
func (q NeighborQuery[T]) Coords() []Point {
	var pts []Point
	if q.grid != nil {
		pts = make([]Point, 0, len(q.dirs))
	}
	for nb := range q.All() {
		pts = append(pts, nb.Coord)
	}
	return pts
}

// Values materializes the values of the matching neighbors, pre-sized to the
// direction count.
func (q NeighborQuery[T]) Values() []T {
	var vals []T
	if q.grid != nil {
		vals = make([]T, 0, len(q.dirs))
	}
	for nb := range q.All() {
		vals = append(vals, nb.Value)
	}
	return vals
}

func (q NeighborQuery[T]) Count() int {
	n := 0
	for range q.All() {
		n++
	}
	return n
}

func (q NeighborQuery[T]) First() (Neighbor[T], bool) {
	for nb := range q.All() {
		return nb, true
	}
	var zero Neighbor[T]
	return zero, false
}
