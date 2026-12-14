// Package grid is a dense 2D cell grid for AoC-style puzzle work: input
// constructors (FromBytes, FromStrings, FromRunes, ...), cell and line
// accessors, an in-place/new-value transform set, and three fluent queries
// (whole-grid Cells, per-cell Neighbors, directional Ray) that filter with
// zero allocations and terminate in iterators or slices.
//
// Cells live in a flat row-major slice; row 0 is the top row and Row grows
// downward. Directions are Top/Right/Bottom/Left with N/E/S/W and Up/Down
// aliases; the grouped sets (CardinalDirs, DiagonalDirs, AllDirs) return
// fresh arrays ordered clockwise from Top. Constructors report malformed
// input as wrapped sentinels (ErrInvalidDimensions, ErrRaggedRows,
// ErrEmptyGrid, ErrUnmappedValue); accessors report out-of-bounds as
// (value, bool) tuples; Must* accessors panic; iterators degrade silently.
// See the Grid type doc for the method-by-method nil-receiver rule.
package grid

import (
	"errors"
	"fmt"
	"iter"
	"math"
	"slices"
)

var (
	ErrInvalidDimensions = errors.New("grid dimensions must be positive")
	ErrRaggedRows        = errors.New("grid rows must all have the same length")
	ErrEmptyGrid         = errors.New("grid must contain at least one row")
	ErrUnmappedValue     = errors.New("grid contains unmapped input value")
)

// Grid is a dense row-major cell grid; row 0 is the top row. Construct with
// the From* constructors in builder.go or New/NewWithFill.
//
// Nil receivers are tolerated method-by-method: the searches (Find, FindAll,
// Count), bulk ops (Apply, FloodFill, CountRegions, CountSequence), whole-grid
// helpers (Clone, Pad, Map, Symmetries, All, Corners, Idx, Pos, Equal,
// String, Cardinals/Surrounding) and all fluent queries degrade to empty or
// false; the direct accessors (At, MustAt, Set, Is, Fill, Replace, Rows,
// Cols, IsInside, Wrap, LookAhead, the Row/Col readers and Seq iterators,
// SubGrid*, Transposed/RotatedCW/RotatedCCW) dereference and panic like any
// nil pointer.
type Grid[T comparable] struct {
	data       []T
	rows, cols int
}

// New allocates a zero-valued grid of exact dimensions.
func New[T comparable](rows, cols int) (*Grid[T], error) {
	if rows <= 0 || cols <= 0 || rows > math.MaxInt/cols {
		return nil, fmt.Errorf("%w: got %dx%d", ErrInvalidDimensions, rows, cols)
	}
	return &Grid[T]{
		data: make([]T, rows*cols),
		rows: rows,
		cols: cols,
	}, nil
}

// NewWithFill allocates a grid of exact dimensions pre-filled with val.
func NewWithFill[T comparable](rows, cols int, val T) (*Grid[T], error) {
	g, err := New[T](rows, cols)
	if err != nil {
		return nil, err
	}
	g.Fill(val)
	return g, nil
}

// NewWithFunc allocates a grid of exact dimensions and initializes each cell
// using fn(row, col) in row-major order.
func NewWithFunc[T comparable](rows, cols int, fn func(row, col int) T) (*Grid[T], error) {
	g, err := New[T](rows, cols)
	if err != nil {
		return nil, err
	}
	idx := 0
	for r := range rows {
		for c := range cols {
			g.data[idx] = fn(r, c)
			idx++
		}
	}
	return g, nil
}

// Map transforms a Grid[T] into a new Grid[U] using fn(Point, T).
func Map[T, U comparable](g *Grid[T], fn func(Point, T) U) *Grid[U] {
	if g == nil {
		return nil
	}
	data := make([]U, len(g.data))
	idx := 0
	for r := range g.rows {
		for c := range g.cols {
			data[idx] = fn(Point{Row: r, Col: c}, g.data[idx])
			idx++
		}
	}
	return &Grid[U]{
		data: data,
		rows: g.rows,
		cols: g.cols,
	}
}

func (g *Grid[T]) Rows() int {
	return g.rows
}

func (g *Grid[T]) Cols() int {
	return g.cols
}

func (g *Grid[T]) IsInside(p Point) bool {
	return uint(p.Row) < uint(g.rows) && uint(p.Col) < uint(g.cols)
}

func (g *Grid[T]) IsOutside(p Point) bool {
	return !g.IsInside(p)
}

// Wrap maps any Point (including negative coordinates) onto the grid via
// toroidal modulo, so the result is always inside. It panics on the
// zero-value or any degenerate grid: with Rows or Cols of zero there is no
// period to wrap against, and returning the point unchanged would silently
// lie — the same programmer-error stance as MustAt. A nil receiver panics
// like any nil pointer, matching the rule on the Grid type doc.
func (g *Grid[T]) Wrap(p Point) Point {
	if g.rows <= 0 || g.cols <= 0 {
		panic("grid.Wrap: grid has no period to wrap against (zero or degenerate dimensions)")
	}
	r := ((p.Row % g.rows) + g.rows) % g.rows
	c := ((p.Col % g.cols) + g.cols) % g.cols
	return Point{Row: r, Col: c}
}

// At returns the value at p and true, or the zero value and false if out of
// bounds. A nil receiver panics like any nil pointer (see the Grid doc for
// the method-by-method nil rule).
func (g *Grid[T]) At(p Point) (T, bool) {
	if uint(p.Row) >= uint(g.rows) || uint(p.Col) >= uint(g.cols) {
		var zero T
		return zero, false
	}
	return g.data[p.Row*g.cols+p.Col], true
}

// MustAt returns the value at p, panicking if out of bounds.
func (g *Grid[T]) MustAt(p Point) T {
	val, ok := g.At(p)
	if !ok {
		g.panicOutOfBounds("MustAt", p)
	}
	return val
}

// LookAhead returns the value of the cell one step from p in direction d,
// and false when that cell is out of bounds. It is shorthand for
// At(p.Move(d)), the peek-next-cell step of movement puzzles.
func (g *Grid[T]) LookAhead(p Point, d Direction) (T, bool) {
	return g.At(p.Move(d))
}

// Set updates the cell at p and returns true, or returns false if out of bounds.
func (g *Grid[T]) Set(p Point, val T) bool {
	if uint(p.Row) >= uint(g.rows) || uint(p.Col) >= uint(g.cols) {
		return false
	}
	g.data[p.Row*g.cols+p.Col] = val
	return true
}

// Is reports whether p is inside the grid and its value equals target.
func (g *Grid[T]) Is(p Point, target T) bool {
	val, ok := g.At(p)
	return ok && val == target
}

// Fill sets every cell in the grid to val.
func (g *Grid[T]) Fill(val T) {
	for i := range g.data {
		g.data[i] = val
	}
}

// Replace replaces all occurrences of oldVal with newVal and returns the number of cells changed.
func (g *Grid[T]) Replace(oldVal, newVal T) int {
	if oldVal == newVal {
		return 0
	}
	count := 0
	for i, v := range g.data {
		if v == oldVal {
			g.data[i] = newVal
			count++
		}
	}
	return count
}

// RowAt returns a safe copy of row r and true, or nil and false if r is out of bounds.
func (g *Grid[T]) RowAt(r int) ([]T, bool) {
	if uint(r) >= uint(g.rows) {
		return nil, false
	}
	start := r * g.cols
	return slices.Clone(g.data[start : start+g.cols]), true
}

// MustRowAt returns row r, panicking if r is out of bounds.
func (g *Grid[T]) MustRowAt(r int) []T {
	row, ok := g.RowAt(r)
	if !ok {
		panic(fmt.Sprintf("grid.MustRowAt: row %d out of bounds (%dx%d)", r, g.rows, g.cols))
	}
	return row
}

// RowInto appends row r into dst[:0] to avoid allocations across repeated calls.
func (g *Grid[T]) RowInto(r int, dst []T) ([]T, bool) {
	if uint(r) >= uint(g.rows) {
		return dst[:0], false
	}
	start := r * g.cols
	return append(dst[:0], g.data[start:start+g.cols]...), true
}

// ColAt returns a newly allocated slice of column c and true, or nil and false if c is out of bounds.
func (g *Grid[T]) ColAt(c int) ([]T, bool) {
	if uint(c) >= uint(g.cols) {
		return nil, false
	}
	col := make([]T, g.rows)
	idx := c
	for r := range g.rows {
		col[r] = g.data[idx]
		idx += g.cols
	}
	return col, true
}

// MustColAt returns a newly allocated column c, panicking if c is out of bounds.
func (g *Grid[T]) MustColAt(c int) []T {
	col, ok := g.ColAt(c)
	if !ok {
		panic(fmt.Sprintf("grid.MustColAt: column %d out of bounds (%dx%d)", c, g.rows, g.cols))
	}
	return col
}

// ColInto writes column c into dst[:0] with zero allocations if cap(dst) >= g.rows.
func (g *Grid[T]) ColInto(c int, dst []T) ([]T, bool) {
	if uint(c) >= uint(g.cols) {
		return dst[:0], false
	}
	if cap(dst) < g.rows {
		dst = make([]T, g.rows)
	} else {
		dst = dst[:g.rows]
	}
	idx := c
	for r := range g.rows {
		dst[r] = g.data[idx]
		idx += g.cols
	}
	return dst, true
}

// SubGridAt returns a newly allocated Grid covering the inclusive rectangle between p1 and p2.
// Returns an error if either point is out of bounds.
func (g *Grid[T]) SubGridAt(p1, p2 Point) (*Grid[T], error) {
	if g.IsOutside(p1) || g.IsOutside(p2) {
		return nil, fmt.Errorf("grid.SubGridAt: points %v, %v out of bounds (%dx%d)", p1, p2, g.rows, g.cols)
	}
	r1, r2 := min(p1.Row, p2.Row), max(p1.Row, p2.Row)
	c1, c2 := min(p1.Col, p2.Col), max(p1.Col, p2.Col)

	sub, err := New[T](r2-r1+1, c2-c1+1)
	if err != nil {
		return nil, err
	}
	g.SubGridInto(p1, p2, sub)
	return sub, nil
}

// SubGridInto copies the inclusive rectangle between p1 and p2 into dst with zero allocations.
// Returns false if points are out of bounds or dst dimensions do not match the subgrid dimensions.
func (g *Grid[T]) SubGridInto(p1, p2 Point, dst *Grid[T]) bool {
	if dst == nil || g.IsOutside(p1) || g.IsOutside(p2) {
		return false
	}
	r1, r2 := min(p1.Row, p2.Row), max(p1.Row, p2.Row)
	c1, c2 := min(p1.Col, p2.Col), max(p1.Col, p2.Col)

	subRows := r2 - r1 + 1
	subCols := c2 - c1 + 1
	if dst.rows != subRows || dst.cols != subCols {
		return false
	}

	for r := range subRows {
		srcStart := (r1+r)*g.cols + c1
		dstStart := r * subCols
		copy(dst.data[dstStart:dstStart+subCols], g.data[srcStart:srcStart+subCols])
	}
	return true
}

// RowSeq yields (col, value) pairs for row r from left to right with zero allocations.
// If r is out of bounds, it yields nothing.
func (g *Grid[T]) RowSeq(r int) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		if uint(r) >= uint(g.rows) {
			return
		}
		row := g.data[r*g.cols : (r+1)*g.cols]
		for c, v := range row {
			if !yield(c, v) {
				return
			}
		}
	}
}

// ColSeq yields (row, value) pairs for column c from top to bottom with zero allocations.
// If c is out of bounds, it yields nothing.
func (g *Grid[T]) ColSeq(c int) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		if uint(c) >= uint(g.cols) {
			return
		}
		idx := c
		for r := range g.rows {
			if !yield(r, g.data[idx]) {
				return
			}
			idx += g.cols
		}
	}
}

// SubGridSeq yields (Point, value) pairs in row-major order for the inclusive
// rectangle between p1 and p2 with zero allocations.
// The yielded Point is the coordinate in the parent grid. If either point is out of bounds, it yields nothing.
func (g *Grid[T]) SubGridSeq(p1, p2 Point) iter.Seq2[Point, T] {
	return func(yield func(Point, T) bool) {
		if g.IsOutside(p1) || g.IsOutside(p2) {
			return
		}
		r1, r2 := min(p1.Row, p2.Row), max(p1.Row, p2.Row)
		c1, c2 := min(p1.Col, p2.Col), max(p1.Col, p2.Col)

		for r := r1; r <= r2; r++ {
			rowOffset := r * g.cols
			for c := c1; c <= c2; c++ {
				if !yield(Point{Row: r, Col: c}, g.data[rowOffset+c]) {
					return
				}
			}
		}
	}
}

// BorderSeq yields (Point, value) pairs clockwise around the outer perimeter of the grid
// starting from (0, 0) with zero allocations.
func (g *Grid[T]) BorderSeq() iter.Seq2[Point, T] {
	return func(yield func(Point, T) bool) {
		if g.rows == 0 || g.cols == 0 {
			return
		}
		// Top edge (left to right)
		for c := range g.cols {
			if !yield(Point{Row: 0, Col: c}, g.data[c]) {
				return
			}
		}
		if g.rows == 1 {
			return
		}
		// Right edge (top+1 to bottom)
		for r := 1; r < g.rows; r++ {
			c := g.cols - 1
			if !yield(Point{Row: r, Col: c}, g.data[r*g.cols+c]) {
				return
			}
		}
		if g.cols == 1 {
			return
		}
		// Bottom edge (right-1 to left)
		bottomRow := (g.rows - 1) * g.cols
		for c := g.cols - 2; c >= 0; c-- {
			if !yield(Point{Row: g.rows - 1, Col: c}, g.data[bottomRow+c]) {
				return
			}
		}
		// Left edge (bottom-1 to top+1)
		for r := g.rows - 2; r >= 1; r-- {
			if !yield(Point{Row: r, Col: 0}, g.data[r*g.cols]) {
				return
			}
		}
	}
}

// Corners returns the four corner points of the grid in clockwise order
// starting from the top-left: (0,0), (0,Cols-1), (Rows-1,Cols-1), (Rows-1,0).
// On degenerate dimensions (Rows or Cols of 1) the four points are not
// deduplicated, so a 1x1 grid yields the same point four times. Read corner
// values with At or MustAt. Zero allocations, nil-grid safe (zero array).
func (g *Grid[T]) Corners() [4]Point {
	if g == nil {
		return [4]Point{}
	}
	return [4]Point{
		{Row: 0, Col: 0},
		{Row: 0, Col: g.cols - 1},
		{Row: g.rows - 1, Col: g.cols - 1},
		{Row: g.rows - 1, Col: 0},
	}
}

// ============================================================================
// Search & Bulk Operations
// ============================================================================

// All yields (Point, value) pairs for every cell in row-major order with zero
// allocations. It is the tuple-shaped counterpart to Cells(), which yields
// CellEntry structs and supports filtering.
func (g *Grid[T]) All() iter.Seq2[Point, T] {
	return func(yield func(Point, T) bool) {
		if g == nil {
			return
		}
		idx := 0
		for r := range g.rows {
			for c := range g.cols {
				if !yield(Point{Row: r, Col: c}, g.data[idx]) {
					return
				}
				idx++
			}
		}
	}
}

// Find returns the coordinates of the first cell (row-major order) whose
// value equals target, or false if no cell matches. A nil receiver degrades
// to (Point{}, false).
func (g *Grid[T]) Find(target T) (Point, bool) {
	if g == nil {
		return Point{}, false
	}
	for i, v := range g.data {
		if v == target {
			return Point{Row: i / g.cols, Col: i % g.cols}, true
		}
	}
	return Point{}, false
}

// FindAll returns the coordinates of every cell whose value equals target, in
// row-major order. Returns nil when nothing matches.
func (g *Grid[T]) FindAll(target T) []Point {
	if g == nil {
		return nil
	}
	var pts []Point
	for i, v := range g.data {
		if v == target {
			pts = append(pts, Point{Row: i / g.cols, Col: i % g.cols})
		}
	}
	return pts
}

// Count returns the number of cells whose value equals target.
func (g *Grid[T]) Count(target T) int {
	n := 0
	if g == nil {
		return n
	}
	for _, v := range g.data {
		if v == target {
			n++
		}
	}
	return n
}

// Idx converts p into its row-major backing index, or -1 if p is out of
// bounds. Useful for addressing auxiliary slices (visited sets, distance
// maps) sized Rows*Cols.
func (g *Grid[T]) Idx(p Point) int {
	if g == nil || g.IsOutside(p) {
		return -1
	}
	return p.Row*g.cols + p.Col
}

// Pos converts a row-major backing index back into coordinates. The index
// must lie in [0, Rows*Cols); other values produce meaningless results.
func (g *Grid[T]) Pos(idx int) Point {
	if g == nil {
		return Point{}
	}
	return Point{Row: idx / g.cols, Col: idx % g.cols}
}

// Apply rewrites every cell in place with fn(Point, value) in row-major
// order, zero allocations. A nil fn leaves the grid untouched.
func (g *Grid[T]) Apply(fn func(Point, T) T) {
	if g == nil || fn == nil {
		return
	}
	idx := 0
	for r := range g.rows {
		for c := range g.cols {
			g.data[idx] = fn(Point{Row: r, Col: c}, g.data[idx])
			idx++
		}
	}
}

// Pad returns a new grid expanded by n cells on every side, with the new
// border filled with val. The original grid is not modified. Pad(0, val) is
// equivalent to Clone. Returns an error for negative padding or when the
// padded dimensions would overflow.
func (g *Grid[T]) Pad(n int, val T) (*Grid[T], error) {
	if g == nil {
		return nil, nil
	}
	if n < 0 {
		return nil, fmt.Errorf("grid.Pad: padding must be non-negative, got %d", n)
	}
	if 2*n > math.MaxInt-g.rows || 2*n > math.MaxInt-g.cols {
		return nil, fmt.Errorf("%w: padding %d overflows %dx%d", ErrInvalidDimensions, n, g.rows, g.cols)
	}
	out, err := NewWithFill[T](g.rows+2*n, g.cols+2*n, val)
	if err != nil {
		return nil, err
	}
	innerCols := g.cols + 2*n
	for r := range g.rows {
		srcStart := r * g.cols
		dstStart := (r+n)*innerCols + n
		copy(out.data[dstStart:dstStart+g.cols], g.data[srcStart:srcStart+g.cols])
	}
	return out, nil
}

// FloodFill replaces every cell 4-connected to p whose value equals target
// with fill, returning the number of cells changed. Returns 0 when p is out
// of bounds, when the cell at p does not equal target, or when
// target == fill. The grid is modified in place.
func (g *Grid[T]) FloodFill(p Point, target, fill T) int {
	if g == nil || g.IsOutside(p) || target == fill {
		return 0
	}
	start := g.Idx(p)
	if g.data[start] != target {
		return 0
	}
	changed := 0
	stack := make([]Point, 0, 64)
	g.data[start] = fill
	changed++
	stack = append(stack, p)
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, d := range cardinalDirs {
			next := cur.Move(d)
			if g.Is(next, target) {
				g.data[g.Idx(next)] = fill
				changed++
				stack = append(stack, next)
			}
		}
	}
	return changed
}

// CountRegions counts the 4-connected regions of cells whose value equals
// target. The grid is not modified.
func (g *Grid[T]) CountRegions(target T) int {
	if g == nil {
		return 0
	}
	visited := make([]bool, len(g.data))
	stack := make([]Point, 0, 64)
	regions := 0
	for i, v := range g.data {
		if v != target || visited[i] {
			continue
		}
		regions++
		visited[i] = true
		stack = append(stack[:0], Point{Row: i / g.cols, Col: i % g.cols})
		for len(stack) > 0 {
			cur := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, d := range cardinalDirs {
				next := cur.Move(d)
				j := g.Idx(next)
				if j >= 0 && !visited[j] && g.data[j] == target {
					visited[j] = true
					stack = append(stack, next)
				}
			}
		}
	}
	return regions
}

// CountSequence counts all occurrences of seq along the 8 directions,
// reading forward only (the reversed sequence is a different sequence).
// Matches may overlap. A single-element sequence is counted once per
// matching cell. Returns 0 for empty sequences or sequences longer than the
// larger grid dimension. Zero allocations.
func (g *Grid[T]) CountSequence(seq []T) int {
	if g == nil || len(seq) == 0 {
		return 0
	}
	if len(seq) == 1 {
		return g.Count(seq[0])
	}
	if len(seq) > max(g.rows, g.cols) {
		return 0
	}
	count := 0
	for i, v := range g.data {
		if v != seq[0] {
			continue
		}
		p := Point{Row: i / g.cols, Col: i % g.cols}
		for _, d := range allDirs {
			if g.matchesSequence(p, d, seq) {
				count++
			}
		}
	}
	return count
}

func (g *Grid[T]) matchesSequence(start Point, d Direction, seq []T) bool {
	p := start
	for k := 1; k < len(seq); k++ {
		p = p.Move(d)
		if !g.Is(p, seq[k]) {
			return false
		}
	}
	return true
}

// ============================================================================
// Lifecycle
// ============================================================================
// Clone returns an independent deep copy of the grid.
func (g *Grid[T]) Clone() *Grid[T] {
	if g == nil {
		return nil
	}
	return &Grid[T]{
		data: slices.Clone(g.data),
		rows: g.rows,
		cols: g.cols,
	}
}

// Equal reports whether both grids have identical dimensions and cell values.
func (g *Grid[T]) Equal(other *Grid[T]) bool {
	if g == other {
		return true
	}
	if g == nil || other == nil {
		return false
	}
	return g.rows == other.rows && g.cols == other.cols && slices.Equal(g.data, other.data)
}

//go:noinline
func (g *Grid[T]) panicOutOfBounds(method string, p Point) {
	panic(fmt.Sprintf("grid.%s: point %v out of bounds (%dx%d)", method, p, g.rows, g.cols))
}
