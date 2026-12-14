package grid_test

import (
	"slices"
	"testing"

	"go.krafteer.com/adventutil/grid"
	"go.krafteer.com/adventutil/internal/testutil"
)

func TestGridQueryBasics(t *testing.T) {
	g, _ := grid.FromRawStrings([]string{"abac"})

	if n := g.Cells().WhereValue('a').Count(); n != 2 {
		t.Fatalf("expected 2 'a' cells, got %d", n)
	}
	if n := g.Cells().WhereNotValue('a').Count(); n != 2 {
		t.Fatalf("expected 2 non-'a' cells, got %d", n)
	}
	if n := g.Cells().Where(func(e grid.CellEntry[byte]) bool { return e.Coord.Col%2 == 0 }).Count(); n != 2 {
		t.Fatalf("expected 2 even columns, got %d", n)
	}
	if n := g.Cells().Where(nil).Count(); n != 4 {
		t.Fatalf("expected nil Where to be a no-op, got %d", n)
	}
	if n := g.Cells().Count(); n != 4 {
		t.Fatalf("expected unfiltered count 4, got %d", n)
	}

	first, ok := g.Cells().WhereValue('b').First()
	if !ok || first.Coord != (grid.Point{Row: 0, Col: 1}) || first.Value != 'b' {
		t.Fatalf("unexpected First: %v, %v", first, ok)
	}
	if _, ok := g.Cells().WhereValue('z').First(); ok {
		t.Fatal("expected First on empty result to fail")
	}

	coords := g.Cells().WhereValue('a').Coords()
	if !slices.Equal(coords, []grid.Point{{Row: 0, Col: 0}, {Row: 0, Col: 2}}) {
		t.Fatalf("unexpected Coords: %v", coords)
	}
	vals := g.Cells().Values()
	if !slices.Equal(vals, []byte("abac")) {
		t.Fatalf("unexpected Values: %v", vals)
	}
	entries := g.Cells().Collect()
	if len(entries) != 4 || entries[0].Value != 'a' || entries[3].Value != 'c' {
		t.Fatalf("unexpected Collect: %v", entries)
	}
}

func TestGridQueryFilterSemantics(t *testing.T) {
	g, _ := grid.FromRawStrings([]string{"abac"})

	cases := []struct {
		name string
		n    int
		q    grid.GridQuery[byte]
	}{
		{"idempotent WhereValue", 2, g.Cells().WhereValue('a').WhereValue('a')},
		{"contradictory WhereValue", 0, g.Cells().WhereValue('a').WhereValue('b')},
		{"WhereNotValue then contradicting WhereValue", 0, g.Cells().WhereNotValue('a').WhereValue('a')},
		{"WhereValue then contradicting WhereNotValue", 0, g.Cells().WhereValue('a').WhereNotValue('a')},
		{"WhereValue then unrelated WhereNotValue", 2, g.Cells().WhereValue('a').WhereNotValue('b')},
		{"duplicate WhereNotValue", 2, g.Cells().WhereNotValue('a').WhereNotValue('a')},
		{"two distinct WhereNotValue", 1, g.Cells().WhereNotValue('a').WhereNotValue('b')},
		{"four distinct WhereNotValue (array slots)", 0, g.Cells().WhereNotValue('a').WhereNotValue('b').WhereNotValue('c').WhereNotValue(0)},
		{"WhereValue after WhereNotValue", 2, g.Cells().WhereNotValue('b').WhereValue('a')},
	}
	for _, tc := range cases {
		if got := tc.q.Count(); got != tc.n {
			t.Fatalf("%s: expected %d, got %d", tc.name, tc.n, got)
		}
	}

	wide, _ := grid.FromRawStrings([]string{"abcde"})
	if got := wide.Cells().WhereNotValue('a').WhereNotValue('b').WhereNotValue('c').WhereNotValue('d').WhereNotValue('e').Count(); got != 0 {
		t.Fatalf("expected overflow WhereNotValue chain to filter everything, got %d", got)
	}
	if got := wide.Cells().WhereNotValue('a').WhereNotValue('b').WhereNotValue('c').WhereNotValue('d').WhereNotValue('x').Count(); got != 1 {
		t.Fatalf("expected overflow WhereNotValue chain to keep 'e', got %d", got)
	}
	if got := wide.Cells().WhereNotValue('a').WhereNotValue('b').WhereNotValue('c').WhereNotValue('d').WhereNotValue('x').WhereValue('e').Count(); got != 1 {
		t.Fatalf("expected WhereValue to compose with overflow chain, got %d", got)
	}

	six, _ := grid.FromRawStrings([]string{"abcdefgh"})
	if got := six.Cells().Where(func(e grid.CellEntry[byte]) bool { return e.Coord.Col != 0 }).
		Where(func(e grid.CellEntry[byte]) bool { return e.Coord.Col != 1 }).
		Where(func(e grid.CellEntry[byte]) bool { return e.Coord.Col != 2 }).
		Where(func(e grid.CellEntry[byte]) bool { return e.Coord.Col != 3 }).
		Where(func(e grid.CellEntry[byte]) bool { return e.Coord.Col != 4 }).
		Where(func(e grid.CellEntry[byte]) bool { return e.Coord.Col != 5 }).Count(); got != 2 {
		t.Fatalf("expected six-predicate chain to keep columns 6-7, got %d", got)
	}
}

func TestGridQueryPresize(t *testing.T) {
	g, _ := grid.NewWithFill(8, 8, byte('.'))

	entries := g.Cells().Collect()
	if len(entries) != 64 || cap(entries) < 64 {
		t.Fatalf("expected unfiltered Collect pre-sized to 64, got len %d cap %d", len(entries), cap(entries))
	}
	pts := g.Cells().Coords()
	if len(pts) != 64 || cap(pts) < 64 {
		t.Fatalf("expected unfiltered Coords pre-sized to 64, got len %d cap %d", len(pts), cap(pts))
	}
	vals := g.Cells().Values()
	if len(vals) != 64 || cap(vals) < 64 {
		t.Fatalf("expected unfiltered Values pre-sized to 64, got len %d cap %d", len(vals), cap(vals))
	}

	filtered := g.Cells().WhereValue('.').Coords()
	if len(filtered) != 64 {
		t.Fatalf("expected 64 filtered coords, got %d", len(filtered))
	}
}

func TestGridQueryNilGrid(t *testing.T) {
	var g *grid.Grid[byte]
	if n := g.Cells().WhereValue('x').Count(); n != 0 {
		t.Fatal("expected nil grid query count 0")
	}
	if pts := g.Cells().Coords(); pts != nil {
		t.Fatal("expected nil grid Coords to be nil")
	}
	if vals := g.Cells().Values(); vals != nil {
		t.Fatal("expected nil grid Values to be nil")
	}
	if entries := g.Cells().Collect(); entries != nil {
		t.Fatal("expected nil grid Collect to be nil")
	}
	if _, ok := g.Cells().First(); ok {
		t.Fatal("expected nil grid First to fail")
	}
}

func TestNeighborQueryScopeAndOrder(t *testing.T) {
	g, _ := grid.NewWithFill(3, 3, byte('.'))
	center := grid.Point{Row: 1, Col: 1}
	corner := grid.Point{Row: 0, Col: 0}
	edge := grid.Point{Row: 0, Col: 1}

	if n := g.Cell(center).Neighbors().Count(); n != 8 {
		t.Fatalf("expected 8 neighbors at center, got %d", n)
	}
	if n := g.Cell(corner).Neighbors().Count(); n != 3 {
		t.Fatalf("expected 3 in-bounds neighbors at corner, got %d", n)
	}
	if n := g.Cell(edge).Neighbors().Count(); n != 5 {
		t.Fatalf("expected 5 in-bounds neighbors at edge, got %d", n)
	}
	if n := g.Cell(corner).Neighbors().IncludeOutOfBounds().Count(); n != 8 {
		t.Fatalf("expected 8 neighbors with OOB included, got %d", n)
	}
	if n := g.Cell(corner).Neighbors().IncludeOutOfBounds().Valid().Count(); n != 3 {
		t.Fatalf("expected Valid() to restore in-bounds-only, got %d", n)
	}
	if n := g.Cell(center).Neighbors().Cardinals().Count(); n != 4 {
		t.Fatalf("expected 4 cardinals, got %d", n)
	}
	if n := g.Cell(center).Neighbors().Diagonals().Count(); n != 4 {
		t.Fatalf("expected 4 diagonals, got %d", n)
	}

	wantClockwise := []grid.Direction{
		grid.Top, grid.TopRight, grid.Right, grid.BottomRight,
		grid.Bottom, grid.BottomLeft, grid.Left, grid.TopLeft,
	}
	got := directionsOf(g.Cell(center).Neighbors().Collect())
	if !slices.Equal(got, wantClockwise) {
		t.Fatalf("unexpected clockwise order: %v", got)
	}

	wantCCW := []grid.Direction{
		grid.Right, grid.TopRight, grid.Top, grid.TopLeft,
		grid.Left, grid.BottomLeft, grid.Bottom, grid.BottomRight,
	}
	got = directionsOf(g.Cell(center).Neighbors().FromRight().CounterClockwise().Collect())
	if !slices.Equal(got, wantCCW) {
		t.Fatalf("unexpected counter-clockwise order from Right: %v", got)
	}

	cardCCW := g.Cell(center).Neighbors().Cardinals().FromRight().CounterClockwise().Collect()
	if len(cardCCW) != 4 || cardCCW[0].Dir != grid.Right || cardCCW[1].Dir != grid.Top {
		t.Fatalf("unexpected CCW cardinal order: %+v", cardCCW)
	}

	for _, tc := range []struct {
		name string
		q    grid.NeighborQuery[byte]
		want grid.Direction
	}{
		{"FromTop", g.Cell(center).Neighbors().FromTop(), grid.Top},
		{"FromTopRight", g.Cell(center).Neighbors().FromTopRight(), grid.TopRight},
		{"FromBottomLeft", g.Cell(center).Neighbors().FromBottomLeft(), grid.BottomLeft},
		{"FromNorth", g.Cell(center).Neighbors().FromNorth(), grid.Top},
		{"FromEast", g.Cell(center).Neighbors().FromEast(), grid.Right},
		{"FromSouth", g.Cell(center).Neighbors().FromSouth(), grid.Bottom},
		{"FromWest", g.Cell(center).Neighbors().FromWest(), grid.Left},
	} {
		nbs := tc.q.Collect()
		if len(nbs) == 0 || nbs[0].Dir != tc.want {
			t.Fatalf("%s: expected first direction %v, got %+v", tc.name, tc.want, nbs)
		}
	}

	resets := g.Cell(center).Neighbors().FromTopRight().Cardinals().Collect()
	if len(resets) == 0 || resets[0].Dir != grid.Top {
		t.Fatalf("expected Cardinals() after diagonal From to reset to Top, got %+v", resets)
	}
}

func directionsOf[T comparable](nbs []grid.Neighbor[T]) []grid.Direction {
	out := make([]grid.Direction, 0, len(nbs))
	for _, nb := range nbs {
		out = append(out, nb.Dir)
	}
	return out
}

func TestNeighborQueryFilters(t *testing.T) {
	g, _ := grid.NewWithFill(3, 3, byte('.'))
	g.Set(grid.Point{Row: 0, Col: 1}, '#')
	center := grid.Point{Row: 1, Col: 1}

	if n := g.Cell(center).Neighbors().WhereValue('.').Count(); n != 7 {
		t.Fatalf("expected 7 '.' neighbors, got %d", n)
	}
	if n := g.Cell(center).Neighbors().WhereNotValue('.').Count(); n != 1 {
		t.Fatalf("expected 1 '#' neighbor, got %d", n)
	}
	if n := g.Cell(center).Neighbors().WhereValue('.').WhereValue('#').Count(); n != 0 {
		t.Fatalf("expected contradictory WhereValue to filter everything, got %d", n)
	}
	if n := g.Cell(center).Neighbors().WhereValue('.').WhereNotValue('.').Count(); n != 0 {
		t.Fatalf("expected eq/ne contradiction to filter everything, got %d", n)
	}
	if n := g.Cell(center).Neighbors().WhereValue('.').WhereNotValue('#').Count(); n != 7 {
		t.Fatalf("expected unrelated WhereNotValue to be a no-op, got %d", n)
	}
	if n := g.Cell(center).Neighbors().IncludeOutOfBounds().WhereValue('.').Count(); n != 7 {
		t.Fatalf("expected OOB neighbors to stay excluded under WhereValue, got %d", n)
	}
	if n := g.Cell(cornerPoint()).Neighbors().IncludeOutOfBounds().WhereNotValue('.').Count(); n != 1 {
		t.Fatalf("expected WhereNotValue to keep the in-bounds '#' but exclude OOB neighbors, got %d", n)
	}
	uniform, _ := grid.NewWithFill(3, 3, byte('.'))
	if n := uniform.Cell(cornerPoint()).Neighbors().IncludeOutOfBounds().WhereNotValue('.').Count(); n != 0 {
		t.Fatalf("expected WhereNotValue to exclude OOB neighbors, got %d", n)
	}

	oobSeen := 0
	for nb := range g.Cell(cornerPoint()).Neighbors().IncludeOutOfBounds().Where(func(nb grid.Neighbor[byte]) bool {
		if !nb.Ok {
			if nb.Value != 0 {
				t.Fatalf("expected zero value on OOB neighbor, got %q", nb.Value)
			}
			oobSeen++
		}
		return true
	}).All() {
		_ = nb
	}
	if oobSeen != 5 {
		t.Fatalf("expected 5 OOB neighbors visible to custom Where at corner, got %d", oobSeen)
	}

	ring, _ := grid.FromRawStrings([]string{"abc", "h.d", "gfe"})
	q := ring.Cell(grid.Point{Row: 1, Col: 1}).Neighbors().
		WhereNotValue('a').WhereNotValue('b').WhereNotValue('c').WhereNotValue('d').WhereNotValue('e')
	if n := q.Count(); n != 3 {
		t.Fatalf("expected overflow chain to keep f,g,h, got %d", n)
	}
	q = q.WhereNotValue('f')
	if n := q.Count(); n != 2 {
		t.Fatalf("expected 6th distinct not-value to hit the fallback path and keep g,h, got %d", n)
	}
	q = q.WhereNotValue('g')
	if n := q.Count(); n != 1 {
		t.Fatalf("expected 7th distinct not-value to keep only h, got %d", n)
	}
	q = q.WhereNotValue('h')
	if n := q.Count(); n != 0 {
		t.Fatalf("expected 8th distinct not-value to filter everything, got %d", n)
	}
	q = q.WhereValue('h')
	if n := q.Count(); n != 0 {
		t.Fatalf("expected WhereValue('h') to contradict the accumulated chain, got %d", n)
	}

	var nilGrid *grid.Grid[byte]
	if n := nilGrid.Cell(grid.Point{}).Neighbors().Count(); n != 0 {
		t.Fatal("expected nil grid neighbor query to yield nothing")
	}
}

func cornerPoint() grid.Point {
	return grid.Point{Row: 0, Col: 0}
}

func TestNeighborQueryFromPanics(t *testing.T) {
	g, _ := grid.NewWithFill(3, 3, byte('.'))
	testutil.MustPanic(t, "From with diagonal on cardinal set", func() {
		_ = g.Cell(grid.Point{Row: 1, Col: 1}).Neighbors().Cardinals().From(grid.TopRight)
	})
	testutil.MustPanic(t, "From with cardinal on diagonal set", func() {
		_ = g.Cell(grid.Point{Row: 1, Col: 1}).Neighbors().Diagonals().From(grid.Top)
	})
}

func TestRayQuery(t *testing.T) {
	g, _ := grid.FromRawStrings([]string{"XMAS", "....", "....", "...."})
	origin := grid.Point{Row: 0, Col: 0}

	if word := string(g.Cell(origin).Ray(grid.Right).Inclusive().Take(4).Values()); word != "XMAS" {
		t.Fatalf("expected XMAS, got %q", word)
	}
	if word := string(g.Cell(origin).Ray(grid.Right).Take(4).Values()); word != "MAS" {
		t.Fatalf("expected exclusive ray to skip the start cell, got %q", word)
	}
	if vals := g.Cell(origin).Ray(grid.Right).Take(0).Values(); len(vals) != 0 {
		t.Fatalf("expected Take(0) to yield nothing, got %v", vals)
	}
	if vals := g.Cell(origin).Ray(grid.Right).Values(); string(vals) != "MAS" {
		t.Fatalf("expected unbounded ray to stop at the edge, got %q", vals)
	}

	incl := string(g.Cell(grid.Point{Row: 0, Col: 3}).Ray(grid.Bottom).Inclusive().Values())
	if incl != "S..." {
		t.Fatalf("expected vertical ray to stop at the edge, got %q", incl)
	}

	diag, _ := grid.FromRawStrings([]string{"X...", ".M..", "..A.", "...S"})
	if word := string(diag.Cell(origin).Ray(grid.BottomRight).Inclusive().Values()); word != "XMAS" {
		t.Fatalf("expected diagonal XMAS, got %q", word)
	}

	until, _ := grid.FromRawStrings([]string{"X.X."})
	if got := until.Cell(grid.Point{Row: 0, Col: 0}).Ray(grid.Right).UntilValue('X').Values(); string(got) != "." {
		t.Fatalf("expected UntilValue to stop before the matching cell, got %q", got)
	}
	if got := until.Cell(grid.Point{Row: 0, Col: 0}).Ray(grid.Right).Until(func(nb grid.Neighbor[byte]) bool { return nb.Value == 'X' }).Values(); string(got) != "." {
		t.Fatalf("expected custom Until to behave the same, got %q", got)
	}
	if got := until.Cell(grid.Point{Row: 0, Col: 0}).Ray(grid.Right).UntilValue('z').Values(); string(got) != ".X." {
		t.Fatalf("expected UntilValue with no match to reach the edge, got %q", got)
	}
	// Until and UntilValue compose: the ray stops before the first cell
	// matching either condition, regardless of the order they were set in.
	stopAtLast := func(nb grid.Neighbor[byte]) bool { return nb.Coord.Col == 3 }
	if got := until.Cell(grid.Point{Row: 0, Col: 0}).Ray(grid.Right).UntilValue('X').Until(stopAtLast).Values(); string(got) != "." {
		t.Fatalf("expected the earlier UntilValue stop to win over Until, got %q", got)
	}
	if got := until.Cell(grid.Point{Row: 0, Col: 0}).Ray(grid.Right).Until(stopAtLast).UntilValue('X').Values(); string(got) != "." {
		t.Fatalf("expected Until set first to compose with UntilValue, got %q", got)
	}
	if got := until.Cell(grid.Point{Row: 0, Col: 0}).Ray(grid.Right).UntilValue('z').Until(stopAtLast).Values(); string(got) != ".X" {
		t.Fatalf("expected Until to stop when UntilValue never matches, got %q", got)
	}

	collect := g.Cell(origin).Ray(grid.Right).Take(3).Collect()
	if len(collect) != 3 || cap(collect) < 3 {
		t.Fatalf("expected Collect to pre-size to Take limit, got len %d cap %d", len(collect), cap(collect))
	}
	if nb, ok := g.Cell(origin).Ray(grid.Right).First(); !ok || nb.Value != 'M' {
		t.Fatalf("unexpected First: %v, %v", nb, ok)
	}
	if n := g.Cell(origin).Ray(grid.Right).Count(); n != 3 {
		t.Fatalf("expected count 3, got %d", n)
	}

	// Exclusive rays may start outside and walk in; inclusive rays from
	// outside start on an invalid cell and yield nothing.
	inside := diag.Cell(grid.Point{Row: -1, Col: 0}).Ray(grid.Bottom).Values()
	if string(inside) != "X..." {
		t.Fatalf("expected exclusive ray from OOB start to walk in, got %q", inside)
	}
	if got := diag.Cell(grid.Point{Row: -1, Col: 0}).Ray(grid.Bottom).Inclusive().Values(); len(got) != 0 {
		t.Fatalf("expected inclusive ray from OOB start to yield nothing, got %v", got)
	}

	var nilGrid *grid.Grid[byte]
	if n := nilGrid.Cell(grid.Point{}).Ray(grid.Right).Count(); n != 0 {
		t.Fatal("expected nil grid ray to yield nothing")
	}

	testutil.MustPanic(t, "Take negative", func() {
		_ = g.Cell(origin).Ray(grid.Right).Take(-1)
	})
	testutil.MustPanic(t, "Ray zero direction", func() {
		_ = g.Cell(origin).Ray(grid.Direction{})
	})
}

func TestCardinalsAndSurrounding(t *testing.T) {
	g, _ := grid.NewWithFunc(3, 3, func(r, c int) int { return r*3 + c })
	center := grid.Point{Row: 1, Col: 1}

	card := g.Cardinals(center)
	if !card.Top.Ok || card.Top.Value != 1 || card.Top.Point != (grid.Point{Row: 0, Col: 1}) {
		t.Fatalf("unexpected Top side: %+v", card.Top)
	}
	if !card.Right.Ok || card.Right.Value != 5 || !card.Bottom.Ok || card.Bottom.Value != 7 ||
		!card.Left.Ok || card.Left.Value != 3 {
		t.Fatalf("unexpected cardinal sides: %+v", card)
	}

	sur := g.Surrounding(center)
	want := map[grid.Direction]int{
		grid.Top: 1, grid.TopRight: 2, grid.Right: 5, grid.BottomRight: 8,
		grid.Bottom: 7, grid.BottomLeft: 6, grid.Left: 3, grid.TopLeft: 0,
	}
	for _, side := range []struct {
		name string
		s    grid.Side[int]
		d    grid.Direction
	}{
		{"Top", sur.Top, grid.Top}, {"TopRight", sur.TopRight, grid.TopRight},
		{"Right", sur.Right, grid.Right}, {"BottomRight", sur.BottomRight, grid.BottomRight},
		{"Bottom", sur.Bottom, grid.Bottom}, {"BottomLeft", sur.BottomLeft, grid.BottomLeft},
		{"Left", sur.Left, grid.Left}, {"TopLeft", sur.TopLeft, grid.TopLeft},
	} {
		if !side.s.Ok || side.s.Value != want[side.d] {
			t.Fatalf("unexpected %s side: %+v", side.name, side.s)
		}
	}

	corner := g.Cardinals(grid.Point{Row: 0, Col: 0})
	if corner.Top.Ok || corner.Left.Ok {
		t.Fatal("expected OOB sides at the top-left corner")
	}
	if corner.Top.Value != 0 || corner.Left.Value != 0 {
		t.Fatal("expected zero values on OOB sides")
	}
	if !corner.Right.Ok || corner.Right.Value != 1 || !corner.Bottom.Ok || corner.Bottom.Value != 3 {
		t.Fatalf("unexpected in-bounds sides at corner: %+v", corner)
	}

	surCorner := g.Surrounding(grid.Point{Row: 0, Col: 0})
	if !surCorner.Right.Ok || !surCorner.Bottom.Ok || !surCorner.BottomRight.Ok {
		t.Fatal("expected in-bounds corner sides")
	}
	if surCorner.Top.Ok || surCorner.TopLeft.Ok || surCorner.TopRight.Ok || surCorner.Left.Ok || surCorner.BottomLeft.Ok {
		t.Fatal("expected exactly three valid sides around the top-left corner")
	}

	// A side of an out-of-bounds point can itself be in bounds.
	outside := g.Surrounding(grid.Point{Row: -1, Col: -1})
	if !outside.BottomRight.Ok || outside.BottomRight.Value != 0 || outside.BottomRight.Point != (grid.Point{Row: 0, Col: 0}) {
		t.Fatalf("expected (0,0) to surround (-1,-1): %+v", outside.BottomRight)
	}

	// Wall-check style usage: a '#' above and grid edge to the left.
	walls, _ := grid.FromRawStrings([]string{"#..", "...", "..."})
	n := walls.Cardinals(grid.Point{Row: 1, Col: 0})
	if !n.Top.Ok || n.Top.Value != '#' {
		t.Fatalf("unexpected wall check: %+v", n)
	}
	if n.Left.Ok {
		t.Fatal("expected the grid edge on the left")
	}

	var nilGrid *grid.Grid[byte]
	nilCard := nilGrid.Cardinals(grid.Point{})
	if nilCard.Top.Ok || nilCard.Right.Ok || nilCard.Bottom.Ok || nilCard.Left.Ok {
		t.Fatal("expected nil grid to report all sides as OOB")
	}
	nilSur := nilGrid.Surrounding(grid.Point{})
	if nilSur.TopRight.Ok || nilSur.BottomLeft.Ok {
		t.Fatal("expected nil grid Surrounding to report all sides as OOB")
	}
}

func TestCorners(t *testing.T) {
	g, _ := grid.NewWithFunc(3, 4, func(r, c int) int { return r*4 + c })

	want := [4]grid.Point{{Row: 0, Col: 0}, {Row: 0, Col: 3}, {Row: 2, Col: 3}, {Row: 2, Col: 0}}
	if got := g.Corners(); got != want {
		t.Fatalf("unexpected corners: %v, want %v", got, want)
	}
	for _, p := range g.Corners() {
		if !g.IsInside(p) {
			t.Fatalf("corner %v is outside the grid", p)
		}
	}
	if g.MustAt(g.Corners()[0]) != 0 || g.MustAt(g.Corners()[1]) != 3 ||
		g.MustAt(g.Corners()[2]) != 11 || g.MustAt(g.Corners()[3]) != 8 {
		t.Fatal("unexpected corner values")
	}

	one, _ := grid.NewWithFill(1, 1, byte('x'))
	single := one.Corners()
	if single[0] != single[1] || single[1] != single[2] || single[2] != single[3] {
		t.Fatalf("expected 1x1 grid to yield the same corner four times, got %v", single)
	}

	line, _ := grid.FromRawStrings([]string{"abcd"})
	lineCorners := line.Corners()
	if lineCorners[0] != (grid.Point{Row: 0, Col: 0}) || lineCorners[1] != (grid.Point{Row: 0, Col: 3}) ||
		lineCorners[2] != (grid.Point{Row: 0, Col: 3}) || lineCorners[3] != (grid.Point{Row: 0, Col: 0}) {
		t.Fatalf("unexpected 1xN corners: %v", lineCorners)
	}

	var nilGrid *grid.Grid[byte]
	if nilGrid.Corners() != [4]grid.Point{} {
		t.Fatal("expected nil grid Corners to return the zero array")
	}
}
