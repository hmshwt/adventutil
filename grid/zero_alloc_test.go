package grid_test

import (
	"testing"

	"go.krafteer.com/adventutil/grid"
	"go.krafteer.com/adventutil/internal/testutil"
)

// zeroAllocCases is the single source of truth for grid's zero-allocation
// claims: TestZeroAllocations enforces it and TestZeroAllocDocs publishes it.
var zeroAllocCases = buildZeroAllocCases()

func buildZeroAllocCases() []testutil.AllocCase {
	g, _ := grid.NewWithFill(50, 50, byte('.'))
	rowBuf := make([]byte, 0, 50)
	colBuf := make([]byte, 0, 50)
	subDst, _ := grid.New[byte](10, 10)
	p1, p2 := grid.Point{Row: 5, Col: 5}, grid.Point{Row: 14, Col: 14}
	center := grid.Point{Row: 25, Col: 25}
	seq := []byte{'.', '#', '.'}

	sg := grid.NewSparse[byte]('.')
	for r := range 8 {
		for c := range 8 {
			sg.Set(grid.Point{Row: r, Col: c}, byte('a'+r))
		}
	}

	return []testutil.AllocCase{
		{Name: "At", Scenario: "in-bounds read on a 50x50 byte grid", Fn: func() {
			_, _ = g.At(center)
		}},
		{Name: "LookAhead", Scenario: "peek one step from an in-bounds point", Fn: func() {
			_, _ = g.LookAhead(center, grid.Top)
		}},
		{Name: "Set", Scenario: "overwrite one in-bounds cell", Fn: func() {
			g.Set(center, '#')
		}},
		{Name: "RowInto", Scenario: "row into a caller buffer with capacity", Fn: func() {
			rowBuf, _ = g.RowInto(10, rowBuf)
		}},
		{Name: "ColInto", Scenario: "column into a caller buffer with capacity", Fn: func() {
			colBuf, _ = g.ColInto(10, colBuf)
		}},
		{Name: "SubGridInto", Scenario: "10x10 subgrid into a pre-sized destination", Fn: func() {
			_ = g.SubGridInto(p1, p2, subDst)
		}},
		{Name: "RowSeq", Scenario: "iterate one row", Fn: func() {
			for range g.RowSeq(10) {
			}
		}},
		{Name: "ColSeq", Scenario: "iterate one column", Fn: func() {
			for range g.ColSeq(10) {
			}
		}},
		{Name: "SubGridSeq", Scenario: "iterate a 10x10 subgrid", Fn: func() {
			for range g.SubGridSeq(p1, p2) {
			}
		}},
		{Name: "BorderSeq", Scenario: "iterate the border", Fn: func() {
			for range g.BorderSeq() {
			}
		}},
		{Name: "All", Scenario: "iterate every cell as (Point, T)", Fn: func() {
			for p, v := range g.All() {
				_, _ = p, v
			}
		}},
		{Name: "Cells.All unfiltered", Scenario: "fluent query with no filters", Fn: func() {
			for e := range g.Cells().All() {
				_ = e
			}
		}},
		{Name: "Cells chained WhereValue + Where", Scenario: "one typed filter plus one custom predicate", Fn: func() {
			q := g.Cells().WhereValue('.').Where(func(e grid.CellEntry[byte]) bool {
				return e.Coord.Row > 0
			})
			for e := range q.All() {
				_ = e
			}
		}},
		{Name: "Neighbors.All with chained Where", Scenario: "cardinals, WhereValue plus a custom Where", Fn: func() {
			q := g.Cell(center).Neighbors().Cardinals().WhereValue('.').Where(func(nb grid.Neighbor[byte]) bool {
				return nb.Coord.Row > 0
			})
			for range q.All() {
			}
		}},
		{Name: "Neighbors chained WhereNotValue x3", Scenario: "three typed exclusions (within the 4-slot array)", Fn: func() {
			q := g.Cell(center).Neighbors().WhereNotValue('.').WhereNotValue('#').WhereNotValue('o')
			for range q.All() {
			}
		}},
		{Name: "Ray.All", Scenario: "10-step ray with Take", Fn: func() {
			for range g.Cell(center).Ray(grid.Right).Take(10).All() {
			}
		}},
		{Name: "Find", Scenario: "search the whole grid for one value", Fn: func() {
			_, _ = g.Find('#')
		}},
		{Name: "Count", Scenario: "count one value over the grid", Fn: func() {
			_ = g.Count('#')
		}},
		{Name: "Idx", Scenario: "point to flat index", Fn: func() {
			_ = g.Idx(center)
		}},
		{Name: "Pos", Scenario: "flat index to point", Fn: func() {
			_ = g.Pos(1250)
		}},
		{Name: "Apply", Scenario: "map every cell with an identity function", Fn: func() {
			g.Apply(func(p grid.Point, v byte) byte { return v })
		}},
		{Name: "CountSequence", Scenario: "three-byte sequence across all 8 directions", Fn: func() {
			_ = g.CountSequence(seq)
		}},
		{Name: "Line", Scenario: "Bresenham between opposite corners", Fn: func() {
			for p := range grid.Line(grid.Point{Row: 0, Col: 0}, grid.Point{Row: 49, Col: 49}) {
				_ = p
			}
		}},
		{Name: "Cardinals", Scenario: "4-side struct accessor around the center", Fn: func() {
			n := g.Cardinals(center)
			_ = n.Top.Value
		}},
		{Name: "Surrounding", Scenario: "8-way struct accessor around the center", Fn: func() {
			n := g.Surrounding(center)
			_ = n.TopLeft.Value
		}},
		{Name: "Corners", Scenario: "four corner points", Fn: func() {
			_ = g.Corners()
		}},
		{Name: "CardinalDirs", Scenario: "direction-set copy", Fn: func() {
			_ = grid.CardinalDirs()
		}},
		{Name: "DiagonalDirs", Scenario: "direction-set copy", Fn: func() {
			_ = grid.DiagonalDirs()
		}},
		{Name: "AllDirs", Scenario: "direction-set copy", Fn: func() {
			_ = grid.AllDirs()
		}},

		{Name: "Sparse At", Scenario: "map read of a live cell", Fn: func() {
			sg.At(grid.Point{Row: 3, Col: 7})
		}},
		{Name: "Sparse At unset", Scenario: "map read of an unset cell (returns fill)", Fn: func() {
			sg.At(grid.Point{Row: 100, Col: 100})
		}},
		{Name: "Sparse Has", Scenario: "membership check", Fn: func() {
			sg.Has(grid.Point{Row: 3, Col: 7})
		}},
		{Name: "Sparse Set live", Scenario: "overwrite a live cell", Fn: func() {
			sg.Set(grid.Point{Row: 3, Col: 7}, 'z')
		}},
		{Name: "Sparse Set fill unstore", Scenario: "set fill (unstors) then restore", Fn: func() {
			sg.Set(grid.Point{Row: 3, Col: 7}, 'a')
			sg.Set(grid.Point{Row: 3, Col: 7}, 'z')
		}},
		{Name: "Sparse Unset and Len", Scenario: "unset a missing cell plus Len", Fn: func() {
			sg.Unset(grid.Point{Row: 100, Col: 100})
			sg.Len()
		}},
		{Name: "Sparse Count", Scenario: "count one value over live cells", Fn: func() {
			sg.Count('c')
		}},
		{Name: "Sparse Bounds", Scenario: "min/max scan over live cells", Fn: func() {
			_, _, _ = sg.Bounds()
		}},
		{Name: "Sparse Points loop", Scenario: "iterate Points", Fn: func() {
			for p := range sg.Points() {
				_ = p
			}
		}},
		{Name: "Sparse All loop", Scenario: "iterate All", Fn: func() {
			for p, v := range sg.All() {
				_, _ = p, v
			}
		}},
	}
}

func TestZeroAllocations(t *testing.T) {
	testutil.RunAllocCases(t, zeroAllocCases)
}

func TestZeroAllocDocs(t *testing.T) {
	testutil.CheckAllocDocs(t, "grid", zeroAllocCases, "zero_alloc.golden.md")
}
