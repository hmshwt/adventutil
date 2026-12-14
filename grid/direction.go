package grid

import "strconv"

type Direction Point

// The canonical direction spelling is the Top/Right/Bottom/Left set (row 0 is
// the top row), with diagonal names composed from it. The compass (N/E/S/W)
// and Up/Down names below are aliases kept for puzzle-input ergonomics; they
// are the same values, not separate directions.
var (
	// Primary cardinal directions (clockwise starting from Top)
	Top    = Direction{-1, 0}
	Right  = Direction{0, 1}
	Bottom = Direction{1, 0}
	Left   = Direction{0, -1}

	// Primary diagonal directions (clockwise starting from TopRight)
	TopRight    = Direction{-1, 1}
	BottomRight = Direction{1, 1}
	BottomLeft  = Direction{1, -1}
	TopLeft     = Direction{-1, -1}

	// Compass aliases
	North     = Top
	East      = Right
	South     = Bottom
	West      = Left
	NorthEast = TopRight
	SouthEast = BottomRight
	SouthWest = BottomLeft
	NorthWest = TopLeft

	// Up/Down aliases
	Up        = Top
	Down      = Bottom
	UpRight   = TopRight
	DownRight = BottomRight
	DownLeft  = BottomLeft
	UpLeft    = TopLeft

	// Grouped direction sets for iteration (ordered clockwise starting from
	// Top). Unexported on purpose: these are the package's internal iteration
	// defaults, and callers get array copies via the CardinalDirs /
	// DiagonalDirs / AllDirs functions, so no shared slice can be mutated.
	cardinalDirs = []Direction{Top, Right, Bottom, Left}
	diagonalDirs = []Direction{TopRight, BottomRight, BottomLeft, TopLeft}
	allDirs      = []Direction{Top, TopRight, Right, BottomRight, Bottom, BottomLeft, Left, TopLeft}
)

// CardinalDirs returns the four cardinal directions, clockwise starting from
// Top, as a fresh array: callers can range and index it, but cannot mutate
// the package's iteration defaults. It allocates nothing.
func CardinalDirs() [4]Direction { return [4]Direction(cardinalDirs) }

// DiagonalDirs returns the four diagonal directions, clockwise starting from
// TopRight, as a fresh array like CardinalDirs.
func DiagonalDirs() [4]Direction { return [4]Direction(diagonalDirs) }

// AllDirs returns all eight directions, clockwise starting from Top, as a
// fresh array like CardinalDirs.
func AllDirs() [8]Direction { return [8]Direction(allDirs) }

// ParseDirection converts common AoC direction characters ('^','v','<','>','U','D','L','R','N','S','E','W')
// into a Direction.
func ParseDirection(b byte) (Direction, bool) {
	switch b {
	case '^', 'U', 'u', 'N', 'n':
		return Top, true
	case '>', 'R', 'r', 'E', 'e':
		return Right, true
	case 'v', 'V', 'D', 'd', 'S', 's':
		return Bottom, true
	case '<', 'L', 'l', 'W', 'w':
		return Left, true
	default:
		return Direction{}, false
	}
}

func (d Direction) Scale(n int) Direction {
	return Direction{Row: d.Row * n, Col: d.Col * n}
}

func (d Direction) TurnRight() Direction {
	return Direction{Row: d.Col, Col: -d.Row}
}

func (d Direction) TurnLeft() Direction {
	return Direction{Row: -d.Col, Col: d.Row}
}

func (d Direction) Opposite() Direction {
	return Direction{Row: -d.Row, Col: -d.Col}
}

func (d Direction) TurnRight45() Direction {
	switch d {
	case Top:
		return TopRight
	case TopRight:
		return Right
	case Right:
		return BottomRight
	case BottomRight:
		return Bottom
	case Bottom:
		return BottomLeft
	case BottomLeft:
		return Left
	case Left:
		return TopLeft
	case TopLeft:
		return Top
	default:
		return d
	}
}

func (d Direction) TurnLeft45() Direction {
	switch d {
	case Top:
		return TopLeft
	case TopLeft:
		return Left
	case Left:
		return BottomLeft
	case BottomLeft:
		return Bottom
	case Bottom:
		return BottomRight
	case BottomRight:
		return Right
	case Right:
		return TopRight
	case TopRight:
		return Top
	default:
		return d
	}
}

// FormatDirection converts a cardinal direction into its canonical AoC
// character ('^', '>', 'v', '<'). It reports false for diagonal, unknown, or
// zero directions, for which no single character exists. It is the inverse of
// ParseDirection for cardinal directions.
func FormatDirection(d Direction) (byte, bool) {
	switch d {
	case Top:
		return '^', true
	case Right:
		return '>', true
	case Bottom:
		return 'v', true
	case Left:
		return '<', true
	default:
		return 0, false
	}
}

// String renders d for debugging and %v output: the canonical cardinal
// characters ('^', '>', 'v', '<') via FormatDirection, compass names for the
// diagonals (NE/SE/SW/NW), and (row,col) — like Point.String — for the zero
// direction and custom slopes. It allocates by design, like every String.
func (d Direction) String() string {
	if ch, ok := FormatDirection(d); ok {
		return string(ch)
	}
	switch d {
	case TopRight:
		return "NE"
	case BottomRight:
		return "SE"
	case BottomLeft:
		return "SW"
	case TopLeft:
		return "NW"
	default:
		return "(" + strconv.Itoa(d.Row) + "," + strconv.Itoa(d.Col) + ")"
	}
}
