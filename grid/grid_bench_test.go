package grid_test

import (
	"bytes"
	"testing"

	"go.krafteer.com/adventutil/grid"
)

func makeBenchGrid(size int) *grid.Grid[byte] {
	g, _ := grid.NewWithFunc(size, size, func(r, c int) byte {
		if (r+c)%7 == 0 {
			return '#'
		}
		return '.'
	})
	return g
}

func BenchmarkFromBytes_140x140(b *testing.B) {
	line := bytes.Repeat([]byte(".#..#.."), 20)
	line = append(line, '\n')
	raw := bytes.Repeat(line, 140)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, err := grid.FromBytes(raw)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFromStrings_140x140(b *testing.B) {
	lines := make([]string, 140)
	row := string(bytes.Repeat([]byte(".#..#.."), 20))
	for i := range lines {
		lines[i] = row
	}
	mapping := map[rune]int{'.': 0, '#': 1}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, err := grid.FromStrings(lines, mapping)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkAtAndSet(b *testing.B) {
	g := makeBenchGrid(140)
	p := grid.Point{Row: 70, Col: 70}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		v, _ := g.At(p)
		g.Set(p, v)
	}
}

func BenchmarkColAt_vs_ColInto_vs_ColSeq(b *testing.B) {
	g := makeBenchGrid(140)

	b.Run("ColAt", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			col, _ := g.ColAt(70)
			_ = col[0]
		}
	})

	b.Run("ColInto", func(b *testing.B) {
		buf := make([]byte, 0, 140)
		b.ReportAllocs()
		for b.Loop() {
			buf, _ = g.ColInto(70, buf)
			_ = buf[0]
		}
	})

	b.Run("ColSeq", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			var sum byte
			for _, v := range g.ColSeq(70) {
				sum += v
			}
			_ = sum
		}
	})
}

func BenchmarkNeighborsQuery(b *testing.B) {
	g := makeBenchGrid(140)
	p := grid.Point{Row: 70, Col: 70}

	b.Run("Cardinals_All_ZeroAlloc", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			count := 0
			for range g.Cell(p).Neighbors().Cardinals().WhereValue('.').All() {
				count++
			}
			_ = count
		}
	})

	b.Run("AllDirs_Collect", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			nbs := g.Cell(p).Neighbors().Collect()
			_ = nbs
		}
	})
}

func BenchmarkRayQuery(b *testing.B) {
	g := makeBenchGrid(140)
	p := grid.Point{Row: 70, Col: 70}

	b.Run("Ray_All_ZeroAlloc", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			count := 0
			for range g.Cell(p).Ray(grid.BottomRight).Take(10).All() {
				count++
			}
			_ = count
		}
	})

	b.Run("Ray_Values_Take10", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			vals := g.Cell(p).Ray(grid.BottomRight).Take(10).Values()
			_ = vals
		}
	})
}

func BenchmarkRotateCW_140x140(b *testing.B) {
	g := makeBenchGrid(140)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		rot := g.RotatedCW()
		_ = rot
	}
}

func BenchmarkAll_140x140(b *testing.B) {
	g := makeBenchGrid(140)

	b.ReportAllocs()
	for b.Loop() {
		var sum int
		for p, v := range g.All() {
			sum += int(v) + p.Row
		}
		_ = sum
	}
}

func BenchmarkFind_140x140(b *testing.B) {
	g := makeBenchGrid(140)

	b.ReportAllocs()
	for b.Loop() {
		p, ok := g.Find('#')
		if !ok {
			b.Fatal("expected to find '#'")
		}
		_ = p
	}
}

func BenchmarkCount_140x140(b *testing.B) {
	g := makeBenchGrid(140)

	b.ReportAllocs()
	for b.Loop() {
		n := g.Count('#')
		if n == 0 {
			b.Fatal("expected non-zero count")
		}
	}
}

func BenchmarkCountSequence(b *testing.B) {
	g, _ := grid.FromRawStrings(func() []string {
		rows := make([]string, 100)
		for i := range rows {
			rows[i] = "XMASXMASXMAS"
		}
		return rows
	}())
	seq := []byte("XMAS")

	b.ReportAllocs()
	for b.Loop() {
		n := g.CountSequence(seq)
		if n == 0 {
			b.Fatal("expected matches")
		}
	}
}

func BenchmarkCellsWhereValue_140x140(b *testing.B) {
	g := makeBenchGrid(140)

	b.ReportAllocs()
	for b.Loop() {
		n := g.Cells().WhereValue('#').Count()
		if n == 0 {
			b.Fatal("expected matches")
		}
	}
}

func BenchmarkFloodFill_140x140(b *testing.B) {
	for b.Loop() {
		g := makeBenchGrid(140)
		if n := g.FloodFill(grid.Point{Row: 0, Col: 0}, '#', 'o'); n == 0 {
			b.Fatal("expected fill")
		}
	}
}

func BenchmarkPad_140x140(b *testing.B) {
	g := makeBenchGrid(140)

	b.ReportAllocs()
	for b.Loop() {
		padded, err := g.Pad(1, '#')
		if err != nil {
			b.Fatal(err)
		}
		_ = padded
	}
}

func BenchmarkSymmetries_10x15(b *testing.B) {
	g, _ := grid.NewWithFunc(10, 15, func(r, c int) byte { return byte(r*15 + c) })

	b.ReportAllocs()
	for b.Loop() {
		count := 0
		for variant := range g.Symmetries() {
			_ = variant
			count++
		}
		if count != 8 {
			b.Fatal("expected 8 symmetries")
		}
	}
}

func BenchmarkCardinalsSurrounding(b *testing.B) {
	g := makeBenchGrid(140)
	p := grid.Point{Row: 70, Col: 70}

	b.Run("Cardinals", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			n := g.Cardinals(p)
			_ = n.Top.Value
		}
	})

	b.Run("Surrounding", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			n := g.Surrounding(p)
			_ = n.TopLeft.Value
		}
	})
}

func makeBenchSparse(size int) *grid.SparseGrid[byte] {
	g := grid.NewSparse[byte]('.')
	for r := range size {
		for c := range size {
			if (r+c)%7 == 0 {
				g.Set(grid.Point{Row: r, Col: c}, '#')
			}
		}
	}
	return g
}

func BenchmarkSparseSetAt(b *testing.B) {
	g := makeBenchSparse(64)
	p := grid.Point{Row: 3, Col: 3}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		g.Set(p, 'x')
		if !g.Has(p) || g.At(p) != 'x' {
			b.Fatal("expected cell to be live")
		}
		g.Set(p, '#')
	}
}

func BenchmarkSparseString_140x140(b *testing.B) {
	g := makeBenchSparse(140)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = g.String()
	}
}

func BenchmarkParsePoint(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _ = grid.ParsePoint("10606,13707")
	}
}

func makeMillionRaw() []byte {
	line := append(bytes.Repeat([]byte(".#"), 500), '\n')
	return bytes.Repeat(line, 1000)
}

func BenchmarkFromBytes_1M(b *testing.B) {
	raw := makeMillionRaw()

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, err := grid.FromBytes(raw)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFloodFill_1M(b *testing.B) {
	g, _ := grid.NewWithFill(1000, 1000, byte('.'))
	p := grid.Point{Row: 500, Col: 500}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		// Two symmetric floods: the second resets the grid for the next.
		if got := g.FloodFill(p, '.', 'x'); got != 1_000_000 {
			b.Fatalf("expected 1000000 cells, got %d", got)
		}
		if got := g.FloodFill(p, 'x', '.'); got != 1_000_000 {
			b.Fatalf("expected 1000000 cells, got %d", got)
		}
	}
}

func BenchmarkSparseSet_1M(b *testing.B) {
	s := grid.NewSparse[byte]('.')
	var pts []grid.Point
	for r := range 1000 {
		for c := range 1000 {
			if (r+c)%2 == 0 {
				pts = append(pts, grid.Point{Row: r, Col: c})
			}
		}
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		for _, p := range pts {
			s.Set(p, '#')
		}
		for _, p := range pts {
			s.Set(p, '.')
		}
	}
}

func BenchmarkSparseBounds_1M(b *testing.B) {
	s := grid.NewSparse[byte]('.')
	for r := range 1000 {
		for c := range 1000 {
			if (r+c)%2 == 0 {
				s.Set(grid.Point{Row: r, Col: c}, '#')
			}
		}
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _, _ = s.Bounds()
	}
}
