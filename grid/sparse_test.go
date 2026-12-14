package grid_test

import (
	"slices"
	"testing"

	"go.krafteer.com/adventutil/grid"
)

func TestSparseGridCore(t *testing.T) {
	var zero grid.SparseGrid[int]
	if v := zero.At(grid.Point{Row: 0, Col: 0}); v != 0 {
		t.Fatalf("expected zero value grid to read 0, got %d", v)
	}
	if zero.Has(grid.Point{}) || zero.Len() != 0 {
		t.Fatal("expected empty zero value grid")
	}
	zero.Set(grid.Point{Row: 1, Col: 2}, 7)
	if v := zero.At(grid.Point{Row: 1, Col: 2}); v != 7 {
		t.Fatalf("expected zero value grid to store, got %d", v)
	}

	g := grid.NewSparse[int](-1)
	if v := g.At(grid.Point{Row: -100, Col: 5}); v != -1 {
		t.Fatalf("expected unset cells to read fill, got %d", v)
	}
	if g.Has(grid.Point{Row: -100, Col: 5}) {
		t.Fatal("expected unset cell to not be live")
	}

	g.Set(grid.Point{Row: -100, Col: 5}, 3)
	if !g.Has(grid.Point{Row: -100, Col: 5}) || g.At(grid.Point{Row: -100, Col: 5}) != 3 {
		t.Fatal("expected Set to store at negative coordinates")
	}
	g.Set(grid.Point{Row: -100, Col: 5}, 4)
	if g.Len() != 1 || g.At(grid.Point{Row: -100, Col: 5}) != 4 {
		t.Fatalf("expected overwrite to keep a single live cell, got len %d", g.Len())
	}

	g.Set(grid.Point{Row: -100, Col: 5}, -1)
	if g.Has(grid.Point{Row: -100, Col: 5}) || g.Len() != 0 || g.At(grid.Point{Row: -100, Col: 5}) != -1 {
		t.Fatal("expected Set with the fill value to unstore the cell")
	}
	g.Set(grid.Point{}, 9)
	g.Unset(grid.Point{})
	if g.Has(grid.Point{}) || g.Len() != 0 {
		t.Fatal("expected Unset to remove the cell")
	}
	g.Unset(grid.Point{Row: 9, Col: 9})
	if g.Len() != 0 {
		t.Fatal("expected Unset of an unset cell to be a no-op")
	}

	g.Set(grid.Point{Row: 1, Col: 1}, 1)
	g.Set(grid.Point{Row: 2, Col: 2}, 2)
	if n := g.Count(1); n != 1 || g.Count(2) != 1 || g.Count(-1) != 0 {
		t.Fatalf("unexpected counts: %d, %d, %d", g.Count(1), g.Count(2), g.Count(-1))
	}

	minP, maxP, ok := g.Bounds()
	if !ok || minP != (grid.Point{Row: 1, Col: 1}) || maxP != (grid.Point{Row: 2, Col: 2}) {
		t.Fatalf("unexpected bounds: %v, %v, %v", minP, maxP, ok)
	}
	g.Set(grid.Point{Row: -3, Col: 10}, 3)
	minP, maxP, _ = g.Bounds()
	if minP != (grid.Point{Row: -3, Col: 1}) || maxP != (grid.Point{Row: 2, Col: 10}) {
		t.Fatalf("unexpected bounds with negatives: %v, %v", minP, maxP)
	}
	if _, _, ok := grid.NewSparse[int](0).Bounds(); ok {
		t.Fatal("expected empty grid to report no bounds")
	}
}

func TestSparseGridIteration(t *testing.T) {
	g := grid.NewSparse[byte]('.')
	live := map[grid.Point]byte{
		{Row: 0, Col: 0}:  'a',
		{Row: 1, Col: -4}: 'b',
		{Row: 2, Col: 2}:  'c',
	}
	for p, v := range live {
		g.Set(p, v)
	}

	seen := make(map[grid.Point]byte)
	for p, v := range g.All() {
		if fill := live[p]; v != fill {
			t.Fatalf("expected %q at %v, got %q", fill, p, v)
		}
		if seen[p] != 0 {
			t.Fatal("expected All to yield each cell once")
		}
		seen[p] = v
	}
	if len(seen) != len(live) {
		t.Fatalf("expected %d live cells, got %d", len(live), len(seen))
	}

	count := 0
	for p := range g.Points() {
		if _, ok := live[p]; !ok {
			t.Fatalf("unexpected point %v", p)
		}
		count++
	}
	if count != len(live) {
		t.Fatalf("expected %d points, got %d", len(live), count)
	}

	var collected []grid.Point
	for p := range g.Points() {
		collected = append(collected, p)
		if len(collected) == 2 {
			break
		}
	}
	if len(collected) != 2 {
		t.Fatalf("expected early stop after 2 points, got %d", len(collected))
	}
}

func TestSparseGridClone(t *testing.T) {
	g := grid.NewSparse[byte]('.')
	g.Set(grid.Point{Row: 0, Col: 0}, 'x')

	c := g.Clone()
	c.Set(grid.Point{Row: 0, Col: 0}, 'y')
	c.Set(grid.Point{Row: 5, Col: 5}, 'z')
	if g.At(grid.Point{Row: 0, Col: 0}) != 'x' || g.Has(grid.Point{Row: 5, Col: 5}) {
		t.Fatal("expected clone to share no storage")
	}
	if c.At(grid.Point{Row: 0, Col: 0}) != 'y' || c.At(grid.Point{Row: 5, Col: 5}) != 'z' {
		t.Fatal("expected clone mutations to persist")
	}

	var zero grid.SparseGrid[byte]
	if zc := zero.Clone(); zc.Len() != 0 || zc.At(grid.Point{}) != 0 {
		t.Fatal("expected cloning a zero value grid to give an empty zero-fill grid")
	}
}

func TestSparseGridString(t *testing.T) {
	g := grid.NewSparse[byte]('.')
	g.Set(grid.Point{Row: -1, Col: -1}, 'x')
	g.Set(grid.Point{Row: 1, Col: 1}, 'y')
	if got, want := g.String(), "x..\n...\n..y"; got != want {
		t.Fatalf("expected:\n%s\ngot:\n%s", want, got)
	}

	ig := grid.NewSparse[int](0)
	ig.Set(grid.Point{Row: 0, Col: 1}, 12)
	ig.Set(grid.Point{Row: 1, Col: 0}, -3)
	if got, want := ig.String(), "0 12\n-3 0"; got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}

	rg := grid.NewSparse[rune]('·')
	rg.Set(grid.Point{Row: 0, Col: 0}, 'µ')
	rg.Set(grid.Point{Row: 0, Col: 2}, 'z')
	if got, want := rg.String(), "µ·z"; got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}

	sg := grid.NewSparse[string]("?")
	sg.Set(grid.Point{Row: 0, Col: 0}, "ab")
	sg.Set(grid.Point{Row: 0, Col: 1}, "c")
	sg.Set(grid.Point{Row: 1, Col: 0}, "d")
	if got, want := sg.String(), "ab c\nd ?"; got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}

	if got := grid.NewSparse[byte]('.').String(); got != "" {
		t.Fatalf("expected empty grid to render as empty string, got %q", got)
	}
	var zero grid.SparseGrid[int]
	if got := zero.String(); got != "" {
		t.Fatalf("expected zero value grid to render as empty string, got %q", got)
	}
}

func TestSparseGridAllOrderUnspecified(t *testing.T) {
	g := grid.NewSparse[int](-1)
	want := make([]grid.Point, 0, 16)
	for r := range 4 {
		for c := range 4 {
			p := grid.Point{Row: r, Col: c}
			g.Set(p, r*4+c)
			want = append(want, p)
		}
	}
	slices.SortFunc(want, func(a, b grid.Point) int {
		if a.Row != b.Row {
			return a.Row - b.Row
		}
		return a.Col - b.Col
	})

	var got []grid.Point
	for p := range g.Points() {
		got = append(got, p)
	}
	slices.SortFunc(got, func(a, b grid.Point) int {
		if a.Row != b.Row {
			return a.Row - b.Row
		}
		return a.Col - b.Col
	})
	if !slices.Equal(got, want) {
		t.Fatalf("expected the same cell set across iterations, got %v", got)
	}
}
