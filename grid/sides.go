package grid

// Side describes one neighboring position of a cell: its coordinate, its
// value, and whether the position lies inside the grid. Ok is false for
// out-of-bounds sides, in which case Value is the zero value.
type Side[T comparable] struct {
	Point Point
	Value T
	Ok    bool
}

// CardinalNeighbors bundles the four orthogonal sides of one cell into a
// single zero-allocation struct, for code that inspects several sides at
// once (wall checks, pipe connections, edge conditions). For iteration or
// filtering use Neighbors().Cardinals() instead.
type CardinalNeighbors[T comparable] struct {
	Top    Side[T]
	Right  Side[T]
	Bottom Side[T]
	Left   Side[T]
}

// SurroundingNeighbors bundles all eight positions around one cell (four
// sides plus four corners) into a single zero-allocation struct. For
// iteration or filtering use Neighbors() instead.
type SurroundingNeighbors[T comparable] struct {
	Top         Side[T]
	TopRight    Side[T]
	Right       Side[T]
	BottomRight Side[T]
	Bottom      Side[T]
	BottomLeft  Side[T]
	Left        Side[T]
	TopLeft     Side[T]
}

// Cardinals returns the four orthogonal sides of p. The point itself may be
// out of bounds; every side is reported independently with Ok=false where it
// falls outside the grid.
func (g *Grid[T]) Cardinals(p Point) CardinalNeighbors[T] {
	return CardinalNeighbors[T]{
		Top:    g.side(p, Top),
		Right:  g.side(p, Right),
		Bottom: g.side(p, Bottom),
		Left:   g.side(p, Left),
	}
}

// Surrounding returns all eight positions around p (four sides plus four
// corners). The point itself may be out of bounds; sides are reported
// independently with Ok=false where they fall outside the grid.
func (g *Grid[T]) Surrounding(p Point) SurroundingNeighbors[T] {
	return SurroundingNeighbors[T]{
		Top:         g.side(p, Top),
		TopRight:    g.side(p, TopRight),
		Right:       g.side(p, Right),
		BottomRight: g.side(p, BottomRight),
		Bottom:      g.side(p, Bottom),
		BottomLeft:  g.side(p, BottomLeft),
		Left:        g.side(p, Left),
		TopLeft:     g.side(p, TopLeft),
	}
}

func (g *Grid[T]) side(p Point, d Direction) Side[T] {
	var s Side[T]
	s.Point = p.Move(d)
	if g == nil {
		return s
	}
	s.Value, s.Ok = g.At(s.Point)
	return s
}
