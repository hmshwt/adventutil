package grid_test

import (
	"fmt"
	"slices"
	"testing"

	"go.krafteer.com/adventutil/grid"
)

func TestPointArithmetic(t *testing.T) {
	p := grid.Point{Row: 2, Col: 3}

	if got := p.Move(grid.Right); got != (grid.Point{Row: 2, Col: 4}) {
		t.Fatalf("unexpected Move: %v", got)
	}
	if got := p.MoveN(grid.Top, 3); got != (grid.Point{Row: -1, Col: 3}) {
		t.Fatalf("unexpected MoveN: %v", got)
	}
	if got := p.Move(grid.Top.Scale(3)); got != (grid.Point{Row: -1, Col: 3}) {
		t.Fatalf("expected MoveN to equal Move(Scale), got %v", got)
	}

	if got := p.Add(grid.Point{Row: -3, Col: 1}); got != (grid.Point{Row: -1, Col: 4}) {
		t.Fatalf("unexpected Add: %v", got)
	}
	if got := p.Sub(grid.Point{Row: 5, Col: 1}); got != (grid.Point{Row: -3, Col: 2}) {
		t.Fatalf("unexpected Sub: %v", got)
	}

	if got := p.Manhattan(grid.Point{Row: -1, Col: -1}); got != 7 {
		t.Fatalf("unexpected Manhattan: %d", got)
	}
	if got := p.Chebyshev(grid.Point{Row: -1, Col: 1}); got != 3 {
		t.Fatalf("unexpected Chebyshev: %d", got)
	}

	other := grid.Point{Row: 4, Col: 7}
	if p.DirectionTo(other) != other.DirectionFrom(p) {
		t.Fatal("expected DirectionTo and DirectionFrom to be inverses")
	}
	if p.DirectionTo(other) != (grid.Direction{Row: 2, Col: 4}) {
		t.Fatalf("unexpected DirectionTo: %v", p.DirectionTo(other))
	}

	if got := p.String(); got != "(2,3)" {
		t.Fatalf("unexpected String: %q", got)
	}
	if got := fmt.Sprintf("%v", grid.Point{Row: -1, Col: 12}); got != "(-1,12)" {
		t.Fatalf("expected %v to use String, got %q", got, "(-1,12)")
	}
}

func TestDirectionConstants(t *testing.T) {
	if grid.Top != (grid.Direction{-1, 0}) || grid.Right != (grid.Direction{0, 1}) ||
		grid.Bottom != (grid.Direction{1, 0}) || grid.Left != (grid.Direction{0, -1}) {
		t.Fatal("unexpected canonical cardinal values")
	}
	if grid.TopRight != (grid.Direction{-1, 1}) || grid.BottomRight != (grid.Direction{1, 1}) ||
		grid.BottomLeft != (grid.Direction{1, -1}) || grid.TopLeft != (grid.Direction{-1, -1}) {
		t.Fatal("unexpected diagonal values")
	}
	if grid.North != grid.Top || grid.East != grid.Right || grid.South != grid.Bottom || grid.West != grid.Left {
		t.Fatal("expected compass aliases to equal canonical values")
	}
	if grid.Up != grid.Top || grid.Down != grid.Bottom || grid.NorthEast != grid.TopRight {
		t.Fatal("expected Up/Down aliases to equal canonical values")
	}
	if got := grid.CardinalDirs(); !slices.Equal(got[:], []grid.Direction{grid.Top, grid.Right, grid.Bottom, grid.Left}) {
		t.Fatal("unexpected CardinalDirs order")
	}
	if got := grid.DiagonalDirs(); !slices.Equal(got[:], []grid.Direction{grid.TopRight, grid.BottomRight, grid.BottomLeft, grid.TopLeft}) {
		t.Fatal("unexpected DiagonalDirs order")
	}
	if got := grid.AllDirs(); !slices.Equal(got[:], []grid.Direction{
		grid.Top, grid.TopRight, grid.Right, grid.BottomRight,
		grid.Bottom, grid.BottomLeft, grid.Left, grid.TopLeft,
	}) {
		t.Fatal("unexpected AllDirs order")
	}
}

func TestDirectionString(t *testing.T) {
	cases := []struct {
		d    grid.Direction
		want string
	}{
		{grid.Top, "^"},
		{grid.Right, ">"},
		{grid.Bottom, "v"},
		{grid.Left, "<"},
		{grid.North, "^"},
		{grid.Up, "^"},
		{grid.TopRight, "NE"},
		{grid.BottomRight, "SE"},
		{grid.BottomLeft, "SW"},
		{grid.TopLeft, "NW"},
		{grid.Direction{}, "(0,0)"},
		{grid.Direction{Row: -2, Col: 1}, "(-2,1)"},
	}
	for _, c := range cases {
		if got := c.d.String(); got != c.want {
			t.Fatalf("direction (%d,%d): String() = %q, want %q", c.d.Row, c.d.Col, got, c.want)
		}
	}
	if got := fmt.Sprintf("%v", grid.TopLeft); got != "NW" {
		t.Fatalf("expected %%v to use String, got %q", got)
	}
}

func TestParseAndFormatDirection(t *testing.T) {
	cases := []struct {
		ch   byte
		want grid.Direction
	}{
		{'^', grid.Top}, {'U', grid.Top}, {'u', grid.Top}, {'N', grid.Top}, {'n', grid.Top},
		{'>', grid.Right}, {'R', grid.Right}, {'r', grid.Right}, {'E', grid.Right}, {'e', grid.Right},
		{'v', grid.Bottom}, {'V', grid.Bottom}, {'D', grid.Bottom}, {'d', grid.Bottom}, {'S', grid.Bottom}, {'s', grid.Bottom},
		{'<', grid.Left}, {'L', grid.Left}, {'l', grid.Left}, {'W', grid.Left}, {'w', grid.Left},
	}
	for _, tc := range cases {
		got, ok := grid.ParseDirection(tc.ch)
		if !ok || got != tc.want {
			t.Fatalf("ParseDirection(%q) = %v, %v; want %v", tc.ch, got, ok, tc.want)
		}
	}
	if _, ok := grid.ParseDirection('x'); ok {
		t.Fatal("expected unknown character to fail")
	}

	formats := map[grid.Direction]byte{
		grid.Top: '^', grid.Right: '>', grid.Bottom: 'v', grid.Left: '<',
	}
	for d, want := range formats {
		got, ok := grid.FormatDirection(d)
		if !ok || got != want {
			t.Fatalf("FormatDirection(%v) = %q, %v; want %q", d, got, ok, want)
		}
	}
	for _, d := range []grid.Direction{grid.TopRight, grid.BottomLeft, {}} {
		if _, ok := grid.FormatDirection(d); ok {
			t.Fatalf("expected FormatDirection(%v) to fail", d)
		}
	}
}

func TestDirectionTurns(t *testing.T) {
	if grid.Top.TurnRight() != grid.Right || grid.Right.TurnRight() != grid.Bottom ||
		grid.Bottom.TurnRight() != grid.Left || grid.Left.TurnRight() != grid.Top {
		t.Fatal("unexpected TurnRight cycle")
	}
	if grid.Top.TurnLeft() != grid.Left || grid.Left.TurnLeft() != grid.Bottom ||
		grid.Bottom.TurnLeft() != grid.Right || grid.Right.TurnLeft() != grid.Top {
		t.Fatal("unexpected TurnLeft cycle")
	}
	if grid.Top.Opposite() != grid.Bottom || grid.Right.Opposite() != grid.Left {
		t.Fatal("unexpected Opposite")
	}

	d := grid.Top
	for _, want := range []grid.Direction{
		grid.TopRight, grid.Right, grid.BottomRight, grid.Bottom,
		grid.BottomLeft, grid.Left, grid.TopLeft, grid.Top,
	} {
		if d = d.TurnRight45(); d != want {
			t.Fatalf("unexpected TurnRight45 step: got %v, want %v", d, want)
		}
	}
	for _, want := range []grid.Direction{
		grid.TopLeft, grid.Left, grid.BottomLeft, grid.Bottom,
		grid.BottomRight, grid.Right, grid.TopRight, grid.Top,
	} {
		if d = d.TurnLeft45(); d != want {
			t.Fatalf("unexpected TurnLeft45 step: got %v, want %v", d, want)
		}
	}

	custom := grid.Direction{Row: 1, Col: 2}
	if custom.TurnRight() != (grid.Direction{Row: 2, Col: -1}) {
		t.Fatalf("unexpected TurnRight on arbitrary vector: %v", custom.TurnRight())
	}
	if custom.TurnRight45() != custom || custom.TurnLeft45() != custom {
		t.Fatal("expected 45-degree turns to pass arbitrary directions through unchanged")
	}
}

func TestLine(t *testing.T) {
	collect := func(p1, p2 grid.Point) []grid.Point {
		var out []grid.Point
		for p := range grid.Line(p1, p2) {
			out = append(out, p)
		}
		return out
	}

	if got := collect(grid.Point{Row: 0, Col: 0}, grid.Point{Row: 0, Col: 3}); !slices.Equal(got, []grid.Point{{0, 0}, {0, 1}, {0, 2}, {0, 3}}) {
		t.Fatalf("unexpected horizontal line: %v", got)
	}
	if got := collect(grid.Point{Row: 0, Col: 0}, grid.Point{Row: 3, Col: 0}); !slices.Equal(got, []grid.Point{{0, 0}, {1, 0}, {2, 0}, {3, 0}}) {
		t.Fatalf("unexpected vertical line: %v", got)
	}
	if got := collect(grid.Point{Row: 0, Col: 0}, grid.Point{Row: 2, Col: 2}); !slices.Equal(got, []grid.Point{{0, 0}, {1, 1}, {2, 2}}) {
		t.Fatalf("unexpected diagonal line: %v", got)
	}
	if got := collect(grid.Point{Row: 0, Col: 0}, grid.Point{Row: 1, Col: 3}); !slices.Equal(got, []grid.Point{{0, 0}, {0, 1}, {1, 2}, {1, 3}}) {
		t.Fatalf("unexpected shallow line: %v", got)
	}
	if got := collect(grid.Point{Row: 0, Col: 0}, grid.Point{Row: 3, Col: 1}); !slices.Equal(got, []grid.Point{{0, 0}, {1, 0}, {2, 1}, {3, 1}}) {
		t.Fatalf("unexpected steep line: %v", got)
	}

	fwd := collect(grid.Point{Row: 0, Col: 0}, grid.Point{Row: 3, Col: 5})
	rev := collect(grid.Point{Row: 3, Col: 5}, grid.Point{Row: 0, Col: 0})
	if len(fwd) != len(rev) {
		t.Fatalf("expected same point count in both directions, got %d vs %d", len(fwd), len(rev))
	}
	for i, p := range fwd {
		if rev[len(rev)-1-i] != p {
			t.Fatalf("expected reversed line to contain the same points, mismatch at %d", i)
		}
	}

	single := collect(grid.Point{Row: 2, Col: 2}, grid.Point{Row: 2, Col: 2})
	if !slices.Equal(single, []grid.Point{{2, 2}}) {
		t.Fatalf("expected single-point line to yield once, got %v", single)
	}

	negative := collect(grid.Point{Row: -2, Col: -2}, grid.Point{Row: 0, Col: 0})
	if !slices.Equal(negative, []grid.Point{{-2, -2}, {-1, -1}, {0, 0}}) {
		t.Fatalf("unexpected negative-coordinate line: %v", negative)
	}

	var early []grid.Point
	for p := range grid.Line(grid.Point{Row: 0, Col: 0}, grid.Point{Row: 10, Col: 0}) {
		early = append(early, p)
		break
	}
	if len(early) != 1 {
		t.Fatal("expected early break to stop Line")
	}
}

func TestParsePoint(t *testing.T) {
	p, ok := grid.ParsePoint("10606,13707")
	if !ok || p != (grid.Point{Row: 10606, Col: 13707}) {
		t.Fatalf("ParsePoint = %v, %v", p, ok)
	}
	if p, ok := grid.ParsePoint("-3,+4"); !ok || p != (grid.Point{Row: -3, Col: 4}) {
		t.Fatalf("expected signed parts to parse, got %v, %v", p, ok)
	}
	if p, ok := grid.ParsePoint(" 5 , 6 "); !ok || p != (grid.Point{Row: 5, Col: 6}) {
		t.Fatalf("expected parts to be trimmed, got %v, %v", p, ok)
	}
	if p, ok := grid.ParsePoint("0,0"); !ok || p != (grid.Point{}) {
		t.Fatalf("expected origin to parse, got %v, %v", p, ok)
	}

	for _, bad := range []string{"", "10606", "a,b", "1,2,3", ",", "1,", ",2", "1,2,3,x"} {
		if p, ok := grid.ParsePoint(bad); ok {
			t.Fatalf("ParsePoint(%q) = %v, expected false", bad, p)
		}
	}
}
