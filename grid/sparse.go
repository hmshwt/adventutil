package grid

import (
	"fmt"
	"iter"
	"strconv"
	"strings"
)

// SparseGrid is a hash-map grid for genuinely infinite puzzles: only cells
// that differ from fill are stored, coordinates may be negative or
// unbounded, and there are no bounds to check.
//
// The zero value is an empty grid whose fill is the zero value of T, ready
// to use:
//
//	var g grid.SparseGrid[byte]
//	g.Set(grid.Point{Row: 3, Col: -2}, '#')
//
// Iteration order of All and Points is map order and unspecified, like Go
// map iteration; String renders in row-major order. Methods use pointer
// receivers; a nil *SparseGrid panics like any nil pointer. SparseGrid is
// not safe for concurrent use.
type SparseGrid[T comparable] struct {
	fill T
	m    map[Point]T
}

// NewSparse returns an empty grid whose unset cells read as fill.
func NewSparse[T comparable](fill T) *SparseGrid[T] {
	return &SparseGrid[T]{fill: fill}
}

// At returns the value at p: the stored value for live cells and fill for
// unset ones. There are no out-of-bounds cells; reading an unset cell is
// not an error.
func (g *SparseGrid[T]) At(p Point) T {
	if v, ok := g.m[p]; ok {
		return v
	}
	return g.fill
}

// Has reports whether p is a live (stored) cell.
func (g *SparseGrid[T]) Has(p Point) bool {
	_, ok := g.m[p]
	return ok
}

// Set stores v at p. Storing the fill value unstores the cell instead, so
// only cells that differ from fill are ever kept and Len, Count, All,
// Points, and Bounds stay free of ghost cells.
func (g *SparseGrid[T]) Set(p Point, v T) {
	if v == g.fill {
		delete(g.m, p)
		return
	}
	if g.m == nil {
		g.m = make(map[Point]T)
	}
	g.m[p] = v
}

// Unset removes the cell at p, making it read as fill again. Unset cells
// are ignored.
func (g *SparseGrid[T]) Unset(p Point) {
	delete(g.m, p)
}

// Len returns the number of live cells.
func (g *SparseGrid[T]) Len() int {
	return len(g.m)
}

// Count returns how many live cells equal v. Fill is never stored, so
// Count(fill) is always 0.
func (g *SparseGrid[T]) Count(v T) int {
	n := 0
	for _, cell := range g.m {
		if cell == v {
			n++
		}
	}
	return n
}

// Points yields every live cell position, in map order.
func (g *SparseGrid[T]) Points() iter.Seq[Point] {
	return func(yield func(Point) bool) {
		for p := range g.m {
			if !yield(p) {
				return
			}
		}
	}
}

// All yields every live cell and its value, in map order. Unset cells,
// which read as fill, are skipped; this differs from the dense Grid.All,
// which yields every cell of the rectangle.
func (g *SparseGrid[T]) All() iter.Seq2[Point, T] {
	return func(yield func(Point, T) bool) {
		for p, v := range g.m {
			if !yield(p, v) {
				return
			}
		}
	}
}

// Bounds returns the bounding rectangle of the live cells as the min and
// max Point, and false for an empty grid. It scans all live cells.
func (g *SparseGrid[T]) Bounds() (Point, Point, bool) {
	var minP, maxP Point
	first := true
	for p := range g.m {
		if first {
			minP, maxP, first = p, p, false
			continue
		}
		minP.Row = min(minP.Row, p.Row)
		minP.Col = min(minP.Col, p.Col)
		maxP.Row = max(maxP.Row, p.Row)
		maxP.Col = max(maxP.Col, p.Col)
	}
	return minP, maxP, !first
}

// Clone returns a copy of g with the same fill and live cells. The result
// shares no storage with g.
func (g *SparseGrid[T]) Clone() *SparseGrid[T] {
	c := NewSparse[T](g.fill)
	if g.m != nil {
		c.m = make(map[Point]T, len(g.m))
		for p, v := range g.m {
			c.m[p] = v
		}
	}
	return c
}

// String renders the bounding rectangle of the live cells, one row per
// line, with fill for unset cells. Byte and rune grids render as compact
// character rows, int grids as space-separated numbers, and every other
// cell type via fmt with space separation, matching the dense Grid. Empty
// grids render as "".
func (g *SparseGrid[T]) String() string {
	minP, maxP, ok := g.Bounds()
	if !ok {
		return ""
	}
	var zero T
	switch any(zero).(type) {
	case byte:
		rows := maxP.Row - minP.Row + 1
		cols := maxP.Col - minP.Col + 1
		var sb strings.Builder
		sb.Grow(rows*(cols+1) - 1)
		for r := minP.Row; r <= maxP.Row; r++ {
			if r > minP.Row {
				sb.WriteByte('\n')
			}
			for c := minP.Col; c <= maxP.Col; c++ {
				sb.WriteByte(any(g.At(Point{Row: r, Col: c})).(byte))
			}
		}
		return sb.String()
	case rune:
		var sb strings.Builder
		for r := minP.Row; r <= maxP.Row; r++ {
			if r > minP.Row {
				sb.WriteByte('\n')
			}
			for c := minP.Col; c <= maxP.Col; c++ {
				sb.WriteRune(any(g.At(Point{Row: r, Col: c})).(rune))
			}
		}
		return sb.String()
	case int:
		var sb strings.Builder
		var buf [20]byte
		for r := minP.Row; r <= maxP.Row; r++ {
			if r > minP.Row {
				sb.WriteByte('\n')
			}
			for c := minP.Col; c <= maxP.Col; c++ {
				if c > minP.Col {
					sb.WriteByte(' ')
				}
				sb.Write(strconv.AppendInt(buf[:0], int64(any(g.At(Point{Row: r, Col: c})).(int)), 10))
			}
		}
		return sb.String()
	default:
		var sb strings.Builder
		for r := minP.Row; r <= maxP.Row; r++ {
			if r > minP.Row {
				sb.WriteByte('\n')
			}
			for c := minP.Col; c <= maxP.Col; c++ {
				if c > minP.Col {
					sb.WriteByte(' ')
				}
				fmt.Fprint(&sb, g.At(Point{Row: r, Col: c}))
			}
		}
		return sb.String()
	}
}
