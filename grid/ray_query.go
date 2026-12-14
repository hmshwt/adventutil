package grid

import (
	"iter"
	"slices"
)

type RayQuery[T comparable] struct {
	grid         *Grid[T]
	start        Point
	dir          Direction
	includeStart bool
	limit        int // -1 means unbounded until grid edge
	stopPred     func(Neighbor[T]) bool
	stopVal      T
	hasStopVal   bool
}

// Ray walks step-by-step from the cell in direction d (excluding the start
// cell by default). It panics when d is the zero direction, which would
// never leave the grid.
func (c Cell[T]) Ray(d Direction) RayQuery[T] {
	if d == (Direction{}) {
		panic("grid: Ray requires a non-zero direction: it would never leave the grid")
	}
	return RayQuery[T]{
		grid:  c.grid,
		start: c.coord,
		dir:   d,
		limit: -1,
	}
}

// Inclusive includes the starting cell as the first step of the ray.
func (q RayQuery[T]) Inclusive() RayQuery[T] {
	q.includeStart = true
	return q
}

// Take limits the ray to at most n steps. Take(0) yields nothing. Take
// panics for negative n, which has no meaning (the internal unbounded
// sentinel is not reachable through this method).
func (q RayQuery[T]) Take(n int) RayQuery[T] {
	if n < 0 {
		panic("grid: Ray.Take requires a non-negative step count")
	}
	q.limit = n
	return q
}

// Until stops walking (excluding the matching cell) when fn returns true.
// Until and UntilValue compose: the ray stops before the first cell
// matching either condition.
func (q RayQuery[T]) Until(fn func(Neighbor[T]) bool) RayQuery[T] {
	q.stopPred = fn
	return q
}

// UntilValue stops walking when a cell equals target. Until and UntilValue
// compose: the ray stops before the first cell matching either condition.
func (q RayQuery[T]) UntilValue(target T) RayQuery[T] {
	q.stopVal = target
	q.hasStopVal = true
	return q
}

func (q RayQuery[T]) All() iter.Seq[Neighbor[T]] {
	return func(yield func(Neighbor[T]) bool) {
		if q.grid == nil {
			return
		}
		curr := q.start
		if !q.includeStart {
			curr = curr.Move(q.dir)
		}

		steps := 0
		for q.limit < 0 || steps < q.limit {
			val, ok := q.grid.At(curr)
			if !ok {
				return
			}

			nb := Neighbor[T]{Coord: curr, Dir: q.dir, Value: val, Ok: true}
			if q.hasStopVal && nb.Value == q.stopVal {
				return
			}
			if q.stopPred != nil && q.stopPred(nb) {
				return
			}

			if !yield(nb) {
				return
			}

			curr = curr.Move(q.dir)
			steps++
		}
	}
}

func (q RayQuery[T]) Collect() []Neighbor[T] {
	if q.limit > 0 {
		out := make([]Neighbor[T], 0, q.limit)
		for nb := range q.All() {
			out = append(out, nb)
		}
		return out
	}
	return slices.Collect(q.All())
}

func (q RayQuery[T]) Coords() []Point {
	var pts []Point
	if q.limit > 0 {
		pts = make([]Point, 0, q.limit)
	}
	for nb := range q.All() {
		pts = append(pts, nb.Coord)
	}
	return pts
}

// Values collects the cell values along the ray (great for matching words like "XMAS").
func (q RayQuery[T]) Values() []T {
	var vals []T
	if q.limit > 0 {
		vals = make([]T, 0, q.limit)
	}
	for nb := range q.All() {
		vals = append(vals, nb.Value)
	}
	return vals
}

func (q RayQuery[T]) First() (Neighbor[T], bool) {
	for nb := range q.All() {
		return nb, true
	}
	var zero Neighbor[T]
	return zero, false
}

func (q RayQuery[T]) Count() int {
	n := 0
	for range q.All() {
		n++
	}
	return n
}
