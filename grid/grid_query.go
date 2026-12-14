package grid

import (
	"iter"
	"slices"
)

// applyPreds evaluates the fixed predicate slot array plus the overflow
// predicate chain against e.
func applyPreds[E any](preds *[4]func(E) bool, predCount int, extra func(E) bool, e E) bool {
	for i := range predCount {
		if !preds[i](e) {
			return false
		}
	}
	return extra == nil || extra(e)
}

type CellEntry[T comparable] struct {
	Coord Point
	Value T
}

// GridQuery is a fluent, filterable query over all cells in row-major order.
// Filters are stored as typed state where possible so that building and
// running a query allocates nothing; custom Where predicates use a fixed
// four-slot array with a chained fallback.
type GridQuery[T comparable] struct {
	grid *Grid[T]

	eqVal T
	hasEq bool

	neVals  [4]T
	neCount int
	neExtra func(T) bool

	preds     [4]func(CellEntry[T]) bool
	predCount int
	extraPred func(CellEntry[T]) bool

	impossible bool
}

// Cells returns a fluent query over all cells in row-major order.
func (g *Grid[T]) Cells() GridQuery[T] {
	return GridQuery[T]{grid: g}
}

func (q GridQuery[T]) Where(fn func(CellEntry[T]) bool) GridQuery[T] {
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
		q.extraPred = func(e CellEntry[T]) bool { return prev(e) && fn(e) }
	}
	return q
}

// WhereValue restricts the query to cells equal to val. Multiple WhereValue
// calls combine; contradictory values filter everything out.
func (q GridQuery[T]) WhereValue(val T) GridQuery[T] {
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

// WhereNotValue excludes cells equal to val. Multiple calls combine; a value
// both required (WhereValue) and excluded filters everything out.
func (q GridQuery[T]) WhereNotValue(val T) GridQuery[T] {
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

func (q GridQuery[T]) neContains(val T) bool {
	return slices.Contains(q.neVals[:q.neCount], val)
}

func (q GridQuery[T]) hasFilters() bool {
	return q.impossible || q.hasEq || q.neCount > 0 || q.neExtra != nil ||
		q.predCount > 0 || q.extraPred != nil
}

func (q *GridQuery[T]) matches(e CellEntry[T]) bool {
	if q.impossible {
		return false
	}
	if q.hasEq && e.Value != q.eqVal {
		return false
	}
	for i := range q.neCount {
		if e.Value == q.neVals[i] {
			return false
		}
	}
	if q.neExtra != nil && !q.neExtra(e.Value) {
		return false
	}
	return applyPreds(&q.preds, q.predCount, q.extraPred, e)
}

func (q GridQuery[T]) All() iter.Seq[CellEntry[T]] {
	return func(yield func(CellEntry[T]) bool) {
		if q.grid == nil {
			return
		}
		idx := 0
		for r := range q.grid.rows {
			for c := range q.grid.cols {
				entry := CellEntry[T]{Coord: Point{Row: r, Col: c}, Value: q.grid.data[idx]}
				idx++
				if q.hasFilters() && !q.matches(entry) {
					continue
				}
				if !yield(entry) {
					return
				}
			}
		}
	}
}

// Collect materializes the matching entries into a slice, pre-sized to the
// grid size when no filter is set.
func (q GridQuery[T]) Collect() []CellEntry[T] {
	var out []CellEntry[T]
	if q.grid != nil && !q.hasFilters() {
		out = make([]CellEntry[T], 0, q.grid.rows*q.grid.cols)
	}
	return slices.AppendSeq(out, q.All())
}

// Coords materializes the coordinates of the matching cells, pre-sized to the
// grid size when no filter is set.
func (q GridQuery[T]) Coords() []Point {
	var pts []Point
	if q.grid != nil && !q.hasFilters() {
		pts = make([]Point, 0, q.grid.rows*q.grid.cols)
	}
	for e := range q.All() {
		pts = append(pts, e.Coord)
	}
	return pts
}

// Values materializes the values of the matching cells, pre-sized to the grid
// size when no filter is set.
func (q GridQuery[T]) Values() []T {
	var vals []T
	if q.grid != nil && !q.hasFilters() {
		vals = make([]T, 0, q.grid.rows*q.grid.cols)
	}
	for e := range q.All() {
		vals = append(vals, e.Value)
	}
	return vals
}

func (q GridQuery[T]) First() (CellEntry[T], bool) {
	for e := range q.All() {
		return e, true
	}
	var zero CellEntry[T]
	return zero, false
}

func (q GridQuery[T]) Count() int {
	n := 0
	for range q.All() {
		n++
	}
	return n
}
