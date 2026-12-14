package grid_test

import (
	"testing"

	"go.krafteer.com/adventutil/grid"
)

// TestMillionCellStress exercises the dense and sparse grids at 1000x1000,
// ten times the benchmark size, asserting the counts the scaling claims
// depend on. Skipped in -short mode; the per-op costs are in
// grid_bench_test.go.
func TestMillionCellStress(t *testing.T) {
	if testing.Short() {
		t.Skip("million-cell stress skipped in -short mode")
	}
	const n = 1000
	const interior = (n - 2) * (n - 2)

	g, err := grid.NewWithFunc(n, n, func(r, c int) byte {
		if r == 0 || c == 0 || r == n-1 || c == n-1 {
			return '#'
		}
		return '.'
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := g.Count('.'); got != interior {
		t.Fatalf("expected %d open cells, got %d", interior, got)
	}
	if !g.IsInside(grid.Point{Row: n - 1, Col: n - 1}) {
		t.Fatal("expected bottom-right corner to be inside")
	}

	if got := g.FloodFill(grid.Point{Row: 1, Col: 1}, '.', 'x'); got != interior {
		t.Fatalf("expected the border to stop the flood at %d cells, got %d", interior, got)
	}
	if got := g.Count('x'); got != interior {
		t.Fatalf("expected flood count to match Count, got %d", got)
	}

	g.Apply(func(_ grid.Point, v byte) byte {
		if v == 'x' {
			return '.'
		}
		return v
	})
	for r := range n {
		g.Set(grid.Point{Row: r, Col: n / 2}, '#')
		g.Set(grid.Point{Row: n / 2, Col: r}, '#')
	}
	if got := g.CountRegions('.'); got != 4 {
		t.Fatalf("expected 4 quadrant regions, got %d", got)
	}

	if got := len(g.String()); got != n*n+n-1 {
		t.Fatalf("expected rendered length %d, got %d", n*n+n-1, got)
	}

	padded, err := g.Pad(1, '?')
	if err != nil {
		t.Fatal(err)
	}
	if padded.Rows() != n+2 || padded.Cols() != n+2 || padded.Count('?') != 4*n+4 {
		t.Fatalf("unexpected pad: %dx%d, %d border cells", padded.Rows(), padded.Cols(), padded.Count('?'))
	}

	p := grid.Point{Row: 517, Col: 833}
	if back := padded.Pos(padded.Idx(p)); back != p {
		t.Fatalf("expected Idx/Pos roundtrip to preserve %v, got %v", p, back)
	}

	s := grid.NewSparse[byte]('.')
	for r := range n {
		for c := range n {
			if (r+c)%2 == 0 {
				s.Set(grid.Point{Row: r, Col: c}, '#')
			}
		}
	}
	const live = n * n / 2
	if s.Len() != live || s.Count('#') != live {
		t.Fatalf("expected %d live cells, got len %d count %d", live, s.Len(), s.Count('#'))
	}
	minP, maxP, ok := s.Bounds()
	if !ok || minP != (grid.Point{Row: 0, Col: 0}) || maxP != (grid.Point{Row: n - 1, Col: n - 1}) {
		t.Fatalf("unexpected sparse bounds: %v, %v, %v", minP, maxP, ok)
	}
	if got := s.At(grid.Point{Row: 3, Col: 3}); got != '#' {
		t.Fatalf("expected sparse read of a live cell to match, got %q", got)
	}
}
