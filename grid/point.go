package grid

import (
	"iter"
	"strconv"
	"strings"

	"go.krafteer.com/adventutil/aumath"
)

type Point struct {
	Row, Col int
}

func (p Point) Move(d Direction) Point {
	return Point{p.Row + d.Row, p.Col + d.Col}
}

func (p Point) MoveN(d Direction, steps int) Point {
	return Point{p.Row + d.Row*steps, p.Col + d.Col*steps}
}

func (p Point) Manhattan(other Point) int {
	return aumath.Abs(p.Row-other.Row) + aumath.Abs(p.Col-other.Col)
}

func (p Point) Chebyshev(other Point) int {
	rowDist := aumath.Abs(p.Row - other.Row)
	colDist := aumath.Abs(p.Col - other.Col)
	return max(rowDist, colDist)
}

func (p Point) DirectionFrom(other Point) Direction {
	return Direction{p.Row - other.Row, p.Col - other.Col}
}

func (p Point) DirectionTo(other Point) Direction {
	return other.DirectionFrom(p)
}

// Add returns the vector sum p + other.
func (p Point) Add(other Point) Point {
	return Point{p.Row + other.Row, p.Col + other.Col}
}

// Sub returns the vector difference p - other.
func (p Point) Sub(other Point) Point {
	return Point{p.Row - other.Row, p.Col - other.Col}
}

// String formats the point as "(row,col)".
func (p Point) String() string {
	return "(" + strconv.Itoa(p.Row) + "," + strconv.Itoa(p.Col) + ")"
}

// ParsePoint parses "row,col" into a Point and reports success, the
// inverse of the coordinate lines of coordinate-list puzzles. Both parts
// are trimmed and must be complete integers; anything else, including a
// second comma or a missing one, reports false:
//
//	grid.ParsePoint("10606,13707") // Point{10606, 13707}, true
func ParsePoint(s string) (Point, bool) {
	left, right, ok := strings.Cut(s, ",")
	if !ok {
		return Point{}, false
	}
	row, err := strconv.Atoi(strings.TrimSpace(left))
	if err != nil {
		return Point{}, false
	}
	col, err := strconv.Atoi(strings.TrimSpace(right))
	if err != nil {
		return Point{}, false
	}
	return Point{Row: row, Col: col}, true
}

// Line yields the points of the Bresenham line from p1 to p2 in order,
// inclusive of both endpoints, with zero allocations. The points are pure
// coordinates; they do not need to lie inside any grid.
func Line(p1, p2 Point) iter.Seq[Point] {
	return func(yield func(Point) bool) {
		x0, y0 := p1.Col, p1.Row
		x1, y1 := p2.Col, p2.Row
		dx := aumath.Abs(x1 - x0)
		dy := -aumath.Abs(y1 - y0)
		sx := -1
		if x0 < x1 {
			sx = 1
		}
		sy := -1
		if y0 < y1 {
			sy = 1
		}
		err := dx + dy
		for {
			if !yield(Point{Row: y0, Col: x0}) {
				return
			}
			if x0 == x1 && y0 == y1 {
				return
			}
			e2 := 2 * err
			if e2 >= dy {
				err += dy
				x0 += sx
			}
			if e2 <= dx {
				err += dx
				y0 += sy
			}
		}
	}
}
