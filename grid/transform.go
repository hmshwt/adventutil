package grid

import (
	"iter"
	"slices"
)

// ============================================================================
// Transformations
// ============================================================================
//
// Flips mutate the receiver in place; the past-tense forms (Transposed,
// RotatedCW, RotatedCCW) return newly allocated grids and leave the receiver
// untouched.

// FlipHorizontal reverses each row in place with zero allocations.
func (g *Grid[T]) FlipHorizontal() {
	for r := range g.rows {
		slices.Reverse(g.data[r*g.cols : (r+1)*g.cols])
	}
}

// FlipVertical reverses the order of rows in place with zero allocations.
func (g *Grid[T]) FlipVertical() {
	top, bottom := 0, g.rows-1
	for top < bottom {
		topRow := g.data[top*g.cols : (top+1)*g.cols]
		botRow := g.data[bottom*g.cols : (bottom+1)*g.cols]
		for c := range g.cols {
			topRow[c], botRow[c] = botRow[c], topRow[c]
		}
		top++
		bottom--
	}
}

// Transposed returns a new grid with rows and columns swapped. The receiver
// is not modified.
func (g *Grid[T]) Transposed() *Grid[T] {
	out := &Grid[T]{
		data: make([]T, len(g.data)),
		rows: g.cols,
		cols: g.rows,
	}
	for r := range g.rows {
		rowOffset := r * g.cols
		for c := range g.cols {
			out.data[c*g.rows+r] = g.data[rowOffset+c]
		}
	}
	return out
}

// RotatedCW returns a new grid rotated 90 degrees clockwise. The receiver is
// not modified.
func (g *Grid[T]) RotatedCW() *Grid[T] {
	out := &Grid[T]{
		data: make([]T, len(g.data)),
		rows: g.cols,
		cols: g.rows,
	}
	for r := range g.rows {
		rowOffset := r * g.cols
		newCol := g.rows - 1 - r
		for c := range g.cols {
			out.data[c*g.rows+newCol] = g.data[rowOffset+c]
		}
	}
	return out
}

// RotatedCCW returns a new grid rotated 90 degrees counter-clockwise. The
// receiver is not modified.
func (g *Grid[T]) RotatedCCW() *Grid[T] {
	out := &Grid[T]{
		data: make([]T, len(g.data)),
		rows: g.cols,
		cols: g.rows,
	}
	for r := range g.rows {
		rowOffset := r * g.cols
		for c := range g.cols {
			newRow := g.cols - 1 - c
			out.data[newRow*g.rows+r] = g.data[rowOffset+c]
		}
	}
	return out
}

// Symmetries yields all 8 flipped/rotated variants of the grid (the dihedral
// group), starting with an independent clone of the receiver: the four
// rotations of g, then the four rotations of g flipped vertically. Every
// yielded grid is newly allocated and independent. Grids that coincide with
// earlier variants (symmetric inputs) are still yielded; deduplicate with
// Equal if needed.
func (g *Grid[T]) Symmetries() iter.Seq[*Grid[T]] {
	return func(yield func(*Grid[T]) bool) {
		if g == nil {
			return
		}
		cur := g.Clone()
		for range 4 {
			next := cur.RotatedCW()
			if !yield(cur) {
				return
			}
			cur = next
		}
		flip := g.Clone()
		flip.FlipVertical()
		for range 4 {
			next := flip.RotatedCW()
			if !yield(flip) {
				return
			}
			flip = next
		}
	}
}
