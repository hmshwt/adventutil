package grid_test

import (
	"errors"
	"iter"
	"math"
	"slices"
	"testing"

	"go.krafteer.com/adventutil/grid"
	"go.krafteer.com/adventutil/internal/testutil"
)

// borderValues collects the values yielded by BorderSeq.
func borderValues[T comparable](g *grid.Grid[T]) []T {
	var out []T
	for _, v := range g.BorderSeq() {
		out = append(out, v)
	}
	return out
}

// seqLen counts the elements yielded by any Seq2.
func seqLen[K, V any](seq iter.Seq2[K, V]) int {
	n := 0
	for range seq {
		n++
	}
	return n
}

func TestNew(t *testing.T) {
	t.Run("validation and overflow", func(t *testing.T) {
		if _, err := grid.New[int](0, 5); !errors.Is(err, grid.ErrInvalidDimensions) {
			t.Fatalf("expected ErrInvalidDimensions for 0 rows, got %v", err)
		}
		if _, err := grid.New[int](5, -1); !errors.Is(err, grid.ErrInvalidDimensions) {
			t.Fatalf("expected ErrInvalidDimensions for -1 cols, got %v", err)
		}
		if _, err := grid.New[int](math.MaxInt, 2); !errors.Is(err, grid.ErrInvalidDimensions) {
			t.Fatalf("expected ErrInvalidDimensions on overflow, got %v", err)
		}
		if _, err := grid.New[int](2, math.MaxInt); !errors.Is(err, grid.ErrInvalidDimensions) {
			t.Fatalf("expected ErrInvalidDimensions on overflow, got %v", err)
		}

		g, err := grid.New[int](3, 4)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if g.Rows() != 3 || g.Cols() != 4 {
			t.Fatalf("expected 3x4, got %dx%d", g.Rows(), g.Cols())
		}
		for p, v := range g.All() {
			if v != 0 {
				t.Fatalf("expected zero value at %v, got %d", p, v)
			}
		}
	})

	t.Run("NewWithFill", func(t *testing.T) {
		filled, err := grid.NewWithFill(2, 3, 7)
		if err != nil {
			t.Fatal(err)
		}
		if got := filled.Count(7); got != 6 {
			t.Fatalf("expected 6 filled cells, got %d", got)
		}
		if _, err := grid.NewWithFill(0, 3, 7); !errors.Is(err, grid.ErrInvalidDimensions) {
			t.Fatalf("expected ErrInvalidDimensions, got %v", err)
		}
	})

	t.Run("NewWithFunc row-major order", func(t *testing.T) {
		fnGrid, err := grid.NewWithFunc(2, 3, func(r, c int) int { return r*10 + c })
		if err != nil {
			t.Fatal(err)
		}
		if got := fnGrid.MustAt(grid.Point{Row: 1, Col: 2}); got != 12 {
			t.Fatalf("expected 12, got %d", got)
		}
		if got := fnGrid.MustAt(grid.Point{Row: 0, Col: 0}); got != 0 {
			t.Fatalf("expected 0, got %d", got)
		}
	})
}

func TestFromSliceAndFrom(t *testing.T) {
	t.Run("FromSlice", func(t *testing.T) {
		g, err := grid.FromSlice([][]int{{1, 2}, {3, 4}})
		if err != nil {
			t.Fatal(err)
		}
		if g.MustAt(grid.Point{Row: 1, Col: 1}) != 4 {
			t.Fatal("unexpected contents")
		}

		if _, err := grid.FromSlice([][]int{}); !errors.Is(err, grid.ErrEmptyGrid) {
			t.Fatalf("expected ErrEmptyGrid, got %v", err)
		}
		if _, err := grid.FromSlice([][]int{{}}); !errors.Is(err, grid.ErrInvalidDimensions) {
			t.Fatalf("expected ErrInvalidDimensions for empty row, got %v", err)
		}
		if _, err := grid.FromSlice([][]int{{1, 2}, {3}}); !errors.Is(err, grid.ErrRaggedRows) {
			t.Fatalf("expected ErrRaggedRows, got %v", err)
		}
		// Note: the rows*cols overflow guard in FromSlice cannot be exercised
		// with real input, since building slices of that size is impossible.
	})

	t.Run("From with mapping", func(t *testing.T) {
		mapping := map[byte]int{'a': 1, 'b': 0}
		g, err := grid.From([][]byte{{'a', 'b'}, {'b', 'a'}}, mapping)
		if err != nil {
			t.Fatal(err)
		}
		if g.MustAt(grid.Point{Row: 0, Col: 0}) != 1 || g.MustAt(grid.Point{Row: 1, Col: 1}) != 1 {
			t.Fatal("unexpected mapping result")
		}

		if _, err := grid.From([][]byte{{'a'}, {'x'}}, mapping); !errors.Is(err, grid.ErrUnmappedValue) {
			t.Fatalf("expected ErrUnmappedValue, got %v", err)
		}
		if _, err := grid.From([][]byte{{'a'}, {}}, mapping); !errors.Is(err, grid.ErrRaggedRows) {
			t.Fatalf("expected ErrRaggedRows, got %v", err)
		}
	})
}

func TestFromStringsAndRunes(t *testing.T) {
	t.Run("FromStrings UTF-8", func(t *testing.T) {
		mapping := map[rune]int{'🌲': 1, '·': 0}
		g, err := grid.FromStrings([]string{"·🌲·", "🌲·🌲"}, mapping)
		if err != nil {
			t.Fatal(err)
		}
		if g.Rows() != 2 || g.Cols() != 3 {
			t.Fatalf("expected 2x3, got %dx%d", g.Rows(), g.Cols())
		}
		if g.MustAt(grid.Point{Row: 0, Col: 1}) != 1 {
			t.Fatal("expected 1 at (0,1)")
		}
		if _, err := grid.FromStrings([]string{"·🔥·"}, mapping); !errors.Is(err, grid.ErrUnmappedValue) {
			t.Fatalf("expected ErrUnmappedValue, got %v", err)
		}
		if _, err := grid.FromStrings([]string{"·🌲", "·"}, mapping); !errors.Is(err, grid.ErrRaggedRows) {
			t.Fatalf("expected ErrRaggedRows measured in runes, got %v", err)
		}
		if _, err := grid.FromStrings(nil, mapping); !errors.Is(err, grid.ErrEmptyGrid) {
			t.Fatalf("expected ErrEmptyGrid, got %v", err)
		}
	})

	t.Run("FromStrings CRLF tolerance", func(t *testing.T) {
		mapping := map[rune]byte{'a': 'a', 'b': 'b', 'c': 'c', 'd': 'd'}
		g, err := grid.FromStrings([]string{"ab\r", "cd"}, mapping)
		if err != nil {
			t.Fatal(err)
		}
		if g.Rows() != 2 || g.Cols() != 2 {
			t.Fatalf("expected 2x2, got %dx%d", g.Rows(), g.Cols())
		}
	})

	t.Run("FromRunes", func(t *testing.T) {
		g, err := grid.FromRunes([]string{"a🌲b", "c·d"})
		if err != nil {
			t.Fatal(err)
		}
		if g.Rows() != 2 || g.Cols() != 3 {
			t.Fatalf("expected 2x3, got %dx%d", g.Rows(), g.Cols())
		}
		if g.MustAt(grid.Point{Row: 0, Col: 1}) != '🌲' {
			t.Fatal("expected tree rune preserved")
		}
		if g.MustAt(grid.Point{Row: 1, Col: 2}) != 'd' {
			t.Fatal("expected 'd' at (1,2)")
		}

		if _, err := grid.FromRunes([]string{"ab", "abc"}); !errors.Is(err, grid.ErrRaggedRows) {
			t.Fatalf("expected ErrRaggedRows, got %v", err)
		}
		if _, err := grid.FromRunes([]string{""}); !errors.Is(err, grid.ErrInvalidDimensions) {
			t.Fatalf("expected ErrInvalidDimensions for empty row, got %v", err)
		}
		if _, err := grid.FromRunes(nil); !errors.Is(err, grid.ErrEmptyGrid) {
			t.Fatalf("expected ErrEmptyGrid, got %v", err)
		}

		crlf, err := grid.FromRunes([]string{"ab\r", "cd"})
		if err != nil {
			t.Fatal(err)
		}
		if crlf.Cols() != 2 {
			t.Fatalf("expected CRLF tolerated, got %d cols", crlf.Cols())
		}
	})
}

func TestFromBytesAndRawStrings(t *testing.T) {
	t.Run("FromBytes", func(t *testing.T) {
		raw := []byte("abc\r\ndef\r\n\n")
		g, err := grid.FromBytes(raw)
		if err != nil {
			t.Fatal(err)
		}
		if g.Rows() != 2 || g.Cols() != 3 {
			t.Fatalf("expected 2x3, got %dx%d", g.Rows(), g.Cols())
		}
		if g.MustAt(grid.Point{Row: 1, Col: 2}) != 'f' {
			t.Fatal("expected 'f'")
		}

		single, err := grid.FromBytes([]byte("abc"))
		if err != nil {
			t.Fatal(err)
		}
		if single.Rows() != 1 || single.Cols() != 3 {
			t.Fatalf("expected 1x3, got %dx%d", single.Rows(), single.Cols())
		}

		if _, err := grid.FromBytes([]byte("abc\nde")); !errors.Is(err, grid.ErrRaggedRows) {
			t.Fatalf("expected ErrRaggedRows, got %v", err)
		}
		if _, err := grid.FromBytes([]byte("\r\n\n")); !errors.Is(err, grid.ErrEmptyGrid) {
			t.Fatalf("expected ErrEmptyGrid, got %v", err)
		}
	})

	t.Run("FromRawStrings", func(t *testing.T) {
		g, err := grid.FromRawStrings([]string{"abc\r", "def"})
		if err != nil {
			t.Fatal(err)
		}
		raw, err := grid.FromBytes([]byte("abc\r\ndef\r\n\n"))
		if err != nil {
			t.Fatal(err)
		}
		if !g.Equal(raw) {
			t.Fatal("expected FromRawStrings and FromBytes to agree")
		}

		if _, err := grid.FromRawStrings([]string{"abc", "de"}); !errors.Is(err, grid.ErrRaggedRows) {
			t.Fatalf("expected ErrRaggedRows, got %v", err)
		}
		if _, err := grid.FromRawStrings(nil); !errors.Is(err, grid.ErrEmptyGrid) {
			t.Fatalf("expected ErrEmptyGrid, got %v", err)
		}
	})
}

func TestBuilder(t *testing.T) {
	g, err := grid.NewBuilder[int]().
		AddRow(1, 2).
		AddRow(3, 4).
		Build()
	if err != nil {
		t.Fatal(err)
	}
	if g.MustAt(grid.Point{Row: 1, Col: 0}) != 3 {
		t.Fatal("expected 3 at (1,0)")
	}

	if _, err := grid.NewBuilder[int]().
		AddRow(1, 2).
		AddRow(3).
		Build(); !errors.Is(err, grid.ErrRaggedRows) {
		t.Fatalf("expected ErrRaggedRows, got %v", err)
	}

	if _, err := grid.NewBuilder[int]().AddRow().Build(); !errors.Is(err, grid.ErrInvalidDimensions) {
		t.Fatalf("expected ErrInvalidDimensions for empty row, got %v", err)
	}

	slice := []int{7, 8}
	g2, err := grid.NewBuilder[int]().AddRow(slice...).Build()
	if err != nil {
		t.Fatal(err)
	}
	if g2.MustAt(grid.Point{Row: 0, Col: 1}) != 8 {
		t.Fatal("expected variadic spread to work")
	}

	b := grid.NewBuilder[int]()
	if _, err := b.AddRow(1).AddRow(2, 3).AddRow(9).Build(); !errors.Is(err, grid.ErrRaggedRows) {
		t.Fatalf("expected first error to latch, got %v", err)
	}

	row := []int{1, 2}
	bg, err := grid.NewBuilder[int]().AddRow(row...).Build()
	if err != nil {
		t.Fatal(err)
	}
	row[0] = 99
	if bg.MustAt(grid.Point{Row: 0, Col: 0}) != 1 {
		t.Fatal("expected AddRow to take a defensive copy")
	}
}

func TestDimensionsAndBounds(t *testing.T) {
	g, _ := grid.NewWithFunc(3, 4, func(r, c int) int { return r*4 + c })

	if g.IsInside(grid.Point{Row: -1, Col: 0}) || g.IsInside(grid.Point{Row: 0, Col: 4}) {
		t.Fatal("expected OOB points to return false")
	}
	if !g.IsInside(grid.Point{Row: 0, Col: 0}) || !g.IsInside(grid.Point{Row: 2, Col: 3}) {
		t.Fatal("expected corners to be inside")
	}
	if !g.IsOutside(grid.Point{Row: 3, Col: 0}) || !g.IsOutside(grid.Point{Row: 0, Col: -1}) {
		t.Fatal("expected IsOutside to complement IsInside")
	}

	wrapCases := []struct {
		in, want grid.Point
	}{
		{grid.Point{Row: -1, Col: 0}, grid.Point{Row: 2, Col: 0}},
		{grid.Point{Row: -4, Col: -1}, grid.Point{Row: 2, Col: 3}},
		{grid.Point{Row: 3, Col: 4}, grid.Point{Row: 0, Col: 0}},
		{grid.Point{Row: 1, Col: 2}, grid.Point{Row: 1, Col: 2}},
	}
	for _, tc := range wrapCases {
		if got := g.Wrap(tc.in); got != tc.want {
			t.Fatalf("Wrap(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}

	var zero grid.Grid[byte]
	testutil.MustPanic(t, "Wrap zero value", func() { zero.Wrap(grid.Point{Row: 1, Col: 1}) })
}

func TestCellAccess(t *testing.T) {
	g, _ := grid.NewWithFunc(2, 3, func(r, c int) int { return r*3 + c })

	if v, ok := g.At(grid.Point{Row: 1, Col: 2}); !ok || v != 5 {
		t.Fatalf("expected (5, true), got (%d, %v)", v, ok)
	}
	if v, ok := g.At(grid.Point{Row: -1, Col: 0}); ok || v != 0 {
		t.Fatalf("expected OOB At to return zero value and false, got (%d, %v)", v, ok)
	}
	if v, ok := g.At(grid.Point{Row: 0, Col: 3}); ok {
		t.Fatalf("expected OOB At to fail, got %d", v)
	}
	if g.MustAt(grid.Point{Row: 0, Col: 0}) != 0 {
		t.Fatal("expected 0 at origin")
	}
	testutil.MustPanic(t, "MustAt OOB", func() { g.MustAt(grid.Point{Row: 2, Col: 0}) })

	if !g.Set(grid.Point{Row: 0, Col: 0}, 42) || g.MustAt(grid.Point{Row: 0, Col: 0}) != 42 {
		t.Fatal("expected Set to persist")
	}
	if g.Set(grid.Point{Row: -1, Col: 0}, 1) || g.Set(grid.Point{Row: 0, Col: 3}, 1) {
		t.Fatal("expected OOB Set to return false")
	}

	if !g.Is(grid.Point{Row: 0, Col: 0}, 42) {
		t.Fatal("expected Is to match")
	}
	if g.Is(grid.Point{Row: 0, Col: 0}, 1) || g.Is(grid.Point{Row: 5, Col: 5}, 42) {
		t.Fatal("expected Is to reject mismatch and OOB")
	}

	if v, ok := g.LookAhead(grid.Point{Row: 1, Col: 1}, grid.Top); !ok || v != 1 {
		t.Fatalf("expected LookAhead Top from (1,1) to read 1, got (%d, %v)", v, ok)
	}
	if v, ok := g.LookAhead(grid.Point{Row: 1, Col: 1}, grid.Right); !ok || v != 5 {
		t.Fatalf("expected LookAhead Right from (1,1) to read 5, got (%d, %v)", v, ok)
	}
	if v, ok := g.LookAhead(grid.Point{Row: 0, Col: 0}, grid.Top); ok || v != 0 {
		t.Fatalf("expected OOB LookAhead to return zero value and false, got (%d, %v)", v, ok)
	}
	if _, ok := g.LookAhead(grid.Point{Row: 1, Col: 2}, grid.Bottom); ok {
		t.Fatal("expected LookAhead past the last cell to fail")
	}

	g.Fill(9)
	if got := g.Count(9); got != 6 {
		t.Fatalf("expected Fill to set all 6 cells, got %d", got)
	}

	rg, _ := grid.FromRawStrings([]string{"aabb"})
	if n := rg.Replace('a', 'b'); n != 2 || rg.Count('b') != 4 {
		t.Fatalf("expected Replace to change 2 cells, got %d", n)
	}
	if n := rg.Replace('b', 'b'); n != 0 {
		t.Fatalf("expected Replace with equal values to be a no-op, got %d", n)
	}
	if n := rg.Replace('x', 'y'); n != 0 {
		t.Fatalf("expected Replace of absent value to be a no-op, got %d", n)
	}
}

func TestIdxPos(t *testing.T) {
	g, _ := grid.NewWithFunc(3, 4, func(r, c int) int { return r*4 + c })

	for r := range 3 {
		for c := range 4 {
			p := grid.Point{Row: r, Col: c}
			idx := g.Idx(p)
			if idx != r*4+c {
				t.Fatalf("Idx(%v) = %d, want %d", p, idx, r*4+c)
			}
			if got := g.Pos(idx); got != p {
				t.Fatalf("Pos(%d) = %v, want %v", idx, got, p)
			}
		}
	}
	if g.Idx(grid.Point{Row: -1, Col: 0}) != -1 || g.Idx(grid.Point{Row: 0, Col: 4}) != -1 {
		t.Fatal("expected OOB Idx to return -1")
	}

	var nilGrid *grid.Grid[int]
	if nilGrid.Idx(grid.Point{Row: 0, Col: 0}) != -1 {
		t.Fatal("expected nil grid Idx to return -1")
	}
	if nilGrid.Pos(0) != (grid.Point{}) {
		t.Fatal("expected nil grid Pos to return zero point")
	}
}

func TestRowsAndCols(t *testing.T) {
	g, _ := grid.NewWithFunc(3, 4, func(r, c int) int { return r*4 + c })

	row1, ok := g.RowAt(1)
	if !ok || !slices.Equal(row1, []int{4, 5, 6, 7}) {
		t.Fatalf("unexpected RowAt(1): %v, %v", row1, ok)
	}
	row1[0] = 99
	if g.MustAt(grid.Point{Row: 1, Col: 0}) != 4 {
		t.Fatal("expected RowAt to return an independent copy")
	}

	if _, ok := g.RowAt(3); ok {
		t.Fatal("expected OOB RowAt to fail")
	}
	if !slices.Equal(g.MustRowAt(2), []int{8, 9, 10, 11}) {
		t.Fatal("unexpected MustRowAt(2)")
	}
	testutil.MustPanic(t, "MustRowAt OOB", func() { g.MustRowAt(-1) })

	buf := make([]int, 0, 10)
	row2, ok := g.RowInto(2, buf)
	if !ok || !slices.Equal(row2, []int{8, 9, 10, 11}) {
		t.Fatalf("unexpected RowInto(2): %v, %v", row2, ok)
	}
	row0, ok := g.RowInto(0, row2)
	if !ok || !slices.Equal(row0, []int{0, 1, 2, 3}) {
		t.Fatal("expected RowInto to reuse the buffer across calls")
	}
	if _, ok := g.RowInto(5, buf); ok || len(buf) != 0 {
		t.Fatalf("expected OOB RowInto to fail and clear, got %v, %v", buf, ok)
	}

	col2, ok := g.ColAt(2)
	if !ok || !slices.Equal(col2, []int{2, 6, 10}) {
		t.Fatalf("unexpected ColAt(2): %v, %v", col2, ok)
	}
	if _, ok := g.ColAt(4); ok {
		t.Fatal("expected OOB ColAt to fail")
	}
	if !slices.Equal(g.MustColAt(1), []int{1, 5, 9}) {
		t.Fatal("unexpected MustColAt(1)")
	}
	testutil.MustPanic(t, "MustColAt OOB", func() { g.MustColAt(-1) })

	smallBuf := make([]int, 0, 1)
	col1, ok := g.ColInto(1, smallBuf)
	if !ok || !slices.Equal(col1, []int{1, 5, 9}) {
		t.Fatalf("expected ColInto to grow an undersized buffer, got %v, %v", col1, ok)
	}
	if _, ok := g.ColInto(9, smallBuf); ok {
		t.Fatal("expected OOB ColInto to fail")
	}
}

func TestSubGrids(t *testing.T) {
	g, _ := grid.NewWithFunc(3, 4, func(r, c int) int { return r*4 + c })

	p1, p2 := grid.Point{Row: 2, Col: 3}, grid.Point{Row: 1, Col: 1}
	sub, err := g.SubGridAt(p1, p2)
	if err != nil {
		t.Fatal(err)
	}
	if sub.Rows() != 2 || sub.Cols() != 3 {
		t.Fatalf("expected 2x3 subgrid, got %dx%d", sub.Rows(), sub.Cols())
	}
	if sub.MustAt(grid.Point{Row: 0, Col: 0}) != 5 || sub.MustAt(grid.Point{Row: 1, Col: 2}) != 11 {
		t.Fatalf("unexpected subgrid contents:\n%s", sub.String())
	}

	if _, err := g.SubGridAt(grid.Point{Row: -1, Col: 0}, p2); err == nil {
		t.Fatal("expected error for OOB subgrid corner")
	}

	dstSub, _ := grid.New[int](2, 3)
	if !g.SubGridInto(p1, p2, dstSub) || !sub.Equal(dstSub) {
		t.Fatal("SubGridInto failed or mismatched SubGridAt")
	}
	if g.SubGridInto(p1, p2, nil) {
		t.Fatal("expected SubGridInto with nil dst to fail")
	}
	mismatch, _ := grid.New[int](3, 2)
	if g.SubGridInto(p1, p2, mismatch) {
		t.Fatal("expected SubGridInto with mismatched dst dims to fail")
	}

	var seqPts []grid.Point
	for pt := range g.SubGridSeq(p1, p2) {
		seqPts = append(seqPts, pt)
	}
	if len(seqPts) != 6 || seqPts[0] != (grid.Point{Row: 1, Col: 1}) || seqPts[5] != (grid.Point{Row: 2, Col: 3}) {
		t.Fatalf("unexpected SubGridSeq points: %v", seqPts)
	}

	var firstOnly []grid.Point
	for pt := range g.SubGridSeq(p1, p2) {
		firstOnly = append(firstOnly, pt)
		break
	}
	if len(firstOnly) != 1 {
		t.Fatal("expected early break to stop SubGridSeq")
	}

	if n := seqLen(g.SubGridSeq(grid.Point{Row: -1, Col: 0}, p2)); n != 0 {
		t.Fatal("expected OOB SubGridSeq to yield nothing")
	}
}

func TestSeqIterators(t *testing.T) {
	g, _ := grid.NewWithFunc(2, 3, func(r, c int) int { return r*3 + c })

	var rowVals []int
	for c, v := range g.RowSeq(1) {
		if c != len(rowVals) {
			t.Fatalf("unexpected RowSeq col index %d", c)
		}
		rowVals = append(rowVals, v)
	}
	if !slices.Equal(rowVals, []int{3, 4, 5}) {
		t.Fatalf("unexpected RowSeq values: %v", rowVals)
	}
	if n := seqLen(g.RowSeq(9)); n != 0 {
		t.Fatal("expected OOB RowSeq to yield nothing")
	}

	var colVals []int
	for r, v := range g.ColSeq(2) {
		colVals = append(colVals, v)
		_ = r
	}
	if !slices.Equal(colVals, []int{2, 5}) {
		t.Fatalf("unexpected ColSeq values: %v", colVals)
	}
	if n := seqLen(g.ColSeq(-1)); n != 0 {
		t.Fatal("expected OOB ColSeq to yield nothing")
	}

	var allPts []grid.Point
	var allVals []int
	for p, v := range g.All() {
		allPts = append(allPts, p)
		allVals = append(allVals, v)
	}
	if len(allPts) != 6 || allPts[0] != (grid.Point{Row: 0, Col: 0}) || allPts[5] != (grid.Point{Row: 1, Col: 2}) {
		t.Fatalf("unexpected All points: %v", allPts)
	}
	if !slices.Equal(allVals, []int{0, 1, 2, 3, 4, 5}) {
		t.Fatalf("unexpected All values: %v", allVals)
	}

	var first []grid.Point
	for p := range g.All() {
		first = append(first, p)
		break
	}
	if len(first) != 1 {
		t.Fatal("expected early break to stop All")
	}

	g3x3, _ := grid.NewWithFunc(3, 3, func(r, c int) int { return r*3 + c })
	var borderVals []int
	for _, v := range g3x3.BorderSeq() {
		borderVals = append(borderVals, v)
	}
	if !slices.Equal(borderVals, []int{0, 1, 2, 5, 8, 7, 6, 3}) {
		t.Fatalf("unexpected BorderSeq: %v", borderVals)
	}

	line, _ := grid.FromRawStrings([]string{"abcd"})
	lineVals := borderValues(line)
	if !slices.Equal(lineVals, []byte("abcd")) {
		t.Fatalf("expected 1xN border without duplicates, got %v", lineVals)
	}

	colGrid, _ := grid.FromRawStrings([]string{"a", "b", "c", "d"})
	colBorderVals := borderValues(colGrid)
	if !slices.Equal(colBorderVals, []byte("abcd")) {
		t.Fatalf("expected Nx1 border without duplicates, got %v", colBorderVals)
	}
}

func TestSearchPrimitives(t *testing.T) {
	g, _ := grid.FromRawStrings([]string{
		"..#.",
		"...#",
		"#..#",
	})

	p, ok := g.Find('#')
	if !ok || p != (grid.Point{Row: 0, Col: 2}) {
		t.Fatalf("expected first '#' at (0,2), got %v, %v", p, ok)
	}
	if p, ok := g.Find('z'); ok || p != (grid.Point{}) {
		t.Fatalf("expected missing Find to return false, got %v, %v", p, ok)
	}

	want := []grid.Point{{Row: 0, Col: 2}, {Row: 1, Col: 3}, {Row: 2, Col: 0}, {Row: 2, Col: 3}}
	got := g.FindAll('#')
	if !slices.Equal(got, want) {
		t.Fatalf("unexpected FindAll: %v, want %v", got, want)
	}
	if got := g.FindAll('z'); got != nil {
		t.Fatalf("expected nil FindAll for absent value, got %v", got)
	}

	if n := g.Count('#'); n != 4 {
		t.Fatalf("expected 4 '#', got %d", n)
	}
	if n := g.Count('.'); n != 8 {
		t.Fatalf("expected 8 '.', got %d", n)
	}

	var nilGrid *grid.Grid[byte]
	if _, ok := nilGrid.Find('.'); ok {
		t.Fatal("expected nil grid Find to fail")
	}
	if nilGrid.FindAll('.') != nil || nilGrid.Count('.') != 0 {
		t.Fatal("expected nil grid search primitives to degrade to empty")
	}
}

func TestMapAndApply(t *testing.T) {
	g, _ := grid.NewWithFunc(2, 3, func(r, c int) int { return r*3 + c + 1 })

	mapped := grid.Map(g, func(p grid.Point, v int) bool { return v%2 == 0 })
	if !mapped.MustAt(grid.Point{Row: 0, Col: 1}) || mapped.MustAt(grid.Point{Row: 0, Col: 0}) {
		t.Fatal("unexpected Map result")
	}
	if mapped.Rows() != 2 || mapped.Cols() != 3 {
		t.Fatal("unexpected Map dims")
	}

	var nilGrid *grid.Grid[int]
	if out := grid.Map(nilGrid, func(p grid.Point, v int) bool { return true }); out != nil {
		t.Fatal("expected Map on nil grid to return nil")
	}

	applyGrid, _ := grid.NewWithFunc(2, 2, func(r, c int) int { return r*2 + c + 1 })
	var seen []grid.Point
	applyGrid.Apply(func(p grid.Point, v int) int {
		seen = append(seen, p)
		return v * 10
	})
	if !slices.Equal(seen, []grid.Point{{Row: 0, Col: 0}, {Row: 0, Col: 1}, {Row: 1, Col: 0}, {Row: 1, Col: 1}}) {
		t.Fatalf("unexpected Apply order: %v", seen)
	}
	for p, v := range applyGrid.All() {
		want := (p.Row*2 + p.Col + 1) * 10
		if v != want {
			t.Fatalf("unexpected Apply result at %v: %d, want %d", p, v, want)
		}
	}

	applyGrid.Apply(nil)
	if got := applyGrid.MustAt(grid.Point{Row: 0, Col: 0}); got != 10 {
		t.Fatalf("expected nil fn to be a no-op, got %d", got)
	}

	nilGrid.Apply(func(p grid.Point, v int) int { return v })
}

func TestTransforms(t *testing.T) {
	g, _ := grid.NewWithFunc(2, 3, func(r, c int) int { return r*3 + c + 1 })

	cw := g.RotatedCW()
	if cw.Rows() != 3 || cw.Cols() != 2 || cw.MustAt(grid.Point{Row: 0, Col: 0}) != 4 || cw.MustAt(grid.Point{Row: 2, Col: 1}) != 3 {
		t.Fatalf("unexpected RotatedCW:\n%s", cw.String())
	}

	ccw := cw.RotatedCCW()
	if !ccw.Equal(g) {
		t.Fatal("RotatedCW followed by RotatedCCW should equal original")
	}

	tr := g.Transposed()
	if tr.Rows() != 3 || tr.Cols() != 2 || tr.MustAt(grid.Point{Row: 2, Col: 1}) != 6 {
		t.Fatalf("unexpected Transposed:\n%s", tr.String())
	}

	clone := g.Clone()
	clone.FlipHorizontal()
	clone.FlipVertical()
	if !clone.Equal(cw.RotatedCW()) {
		t.Fatal("FlipH + FlipV should equal RotatedCW twice")
	}

	flipped := g.Clone()
	flipped.FlipHorizontal()
	if flipped.MustAt(grid.Point{Row: 0, Col: 0}) != 3 || flipped.MustAt(grid.Point{Row: 1, Col: 2}) != 4 {
		t.Fatalf("unexpected FlipHorizontal:\n%s", flipped.String())
	}
	if g.MustAt(grid.Point{Row: 0, Col: 0}) != 1 {
		t.Fatal("expected flips to mutate only the receiver")
	}

	fv := g.Clone()
	fv.FlipVertical()
	if fv.MustAt(grid.Point{Row: 0, Col: 0}) != 4 || fv.MustAt(grid.Point{Row: 1, Col: 0}) != 1 {
		t.Fatalf("unexpected FlipVertical:\n%s", fv.String())
	}
}

func TestSymmetries(t *testing.T) {
	g, _ := grid.NewWithFunc(2, 3, func(r, c int) int { return r*3 + c + 1 })

	var variants []*grid.Grid[int]
	for variant := range g.Symmetries() {
		variants = append(variants, variant)
	}
	if len(variants) != 8 {
		t.Fatalf("expected 8 symmetries, got %d", len(variants))
	}
	if !variants[0].Equal(g) {
		t.Fatal("expected first symmetry to equal the original")
	}
	if !variants[1].Equal(g.RotatedCW()) || !variants[2].Equal(g.RotatedCW().RotatedCW()) {
		t.Fatal("expected variants 1-2 to be rotations")
	}
	if !variants[4].Equal(func() *grid.Grid[int] { fv := g.Clone(); fv.FlipVertical(); return fv }()) {
		t.Fatal("expected variant 4 to be the vertical flip")
	}
	if !variants[5].Equal(g.Transposed()) {
		t.Fatal("expected variant 5 to equal the transpose")
	}

	unique := 0
	for i, a := range variants {
		dup := false
		for _, b := range variants[i+1:] {
			if a.Equal(b) {
				dup = true
				break
			}
		}
		if !dup {
			unique++
		}
	}
	if unique != 8 {
		t.Fatalf("expected 8 distinct symmetries for asymmetric grid, got %d", unique)
	}

	variants[0].Fill(0)
	if g.MustAt(grid.Point{Row: 0, Col: 0}) != 1 {
		t.Fatal("expected yielded variants to be independent copies")
	}

	// Mutating a yielded grid mid-iteration must not corrupt later variants:
	// each variant is derived before the previous one is yielded.
	i := 0
	var second *grid.Grid[int]
	for variant := range g.Symmetries() {
		if i == 0 {
			variant.Fill(0)
		}
		if i == 1 {
			second = variant
			break
		}
		i++
	}
	if !second.Equal(g.RotatedCW()) {
		t.Fatalf("expected mutating variant 0 not to corrupt variant 1:\n%s", second.String())
	}
	i = 0
	var sixth *grid.Grid[int]
	for variant := range g.Symmetries() {
		if i == 4 {
			variant.Fill(0)
		}
		if i == 5 {
			sixth = variant
			break
		}
		i++
	}
	if !sixth.Equal(g.Transposed()) {
		t.Fatalf("expected mutating variant 4 not to corrupt variant 5:\n%s", sixth.String())
	}

	square, _ := grid.NewWithFill(2, 2, 7)
	count := 0
	for range square.Symmetries() {
		count++
	}
	if count != 8 {
		t.Fatalf("expected 8 yielded variants even for symmetric grids, got %d", count)
	}

	var nilGrid *grid.Grid[int]
	for range nilGrid.Symmetries() {
		t.Fatal("expected no variants from nil grid")
	}
}

func TestCloneAndEqual(t *testing.T) {
	g, _ := grid.NewWithFunc(2, 3, func(r, c int) int { return r * 3 })

	clone := g.Clone()
	if !clone.Equal(g) {
		t.Fatal("expected clone to equal original")
	}
	clone.Fill(99)
	if g.MustAt(grid.Point{Row: 0, Col: 0}) == 99 || clone.Equal(g) {
		t.Fatal("expected clone to be independent")
	}

	other, _ := grid.NewWithFunc(2, 3, func(r, c int) int { return r * 3 })
	if !g.Equal(other) {
		t.Fatal("expected equal contents to compare equal")
	}

	diffVal, _ := grid.NewWithFunc(2, 3, func(r, c int) int { return r*3 + 1 })
	if g.Equal(diffVal) {
		t.Fatal("expected different contents to compare unequal")
	}
	diffDims, _ := grid.NewWithFunc(3, 2, func(r, c int) int { return 0 })
	if g.Equal(diffDims) {
		t.Fatal("expected different dims to compare unequal")
	}

	var nilGrid *grid.Grid[int]
	if !nilGrid.Equal(nil) {
		t.Fatal("expected nil == nil")
	}
	if nilGrid.Equal(g) || g.Equal(nil) {
		t.Fatal("expected nil vs non-nil to compare unequal")
	}
}

func TestString(t *testing.T) {
	byteGrid, _ := grid.FromRawStrings([]string{"abc", "def"})
	if got := byteGrid.String(); got != "abc\ndef" {
		t.Fatalf("unexpected byte grid rendering: %q", got)
	}

	runeGrid, _ := grid.FromRunes([]string{"x🌲y", "b·c"})
	if got := runeGrid.String(); got != "x🌲y\nb·c" {
		t.Fatalf("unexpected rune grid rendering: %q", got)
	}

	intGrid, _ := grid.NewWithFunc(2, 3, func(r, c int) int { return r*3 + c })
	intGrid.Set(grid.Point{Row: 1, Col: 0}, -4)
	if got := intGrid.String(); got != "0 1 2\n-4 4 5" {
		t.Fatalf("unexpected int grid rendering: %q", got)
	}

	strGrid, _ := grid.NewWithFill(1, 2, "x")
	if got := strGrid.String(); got != "x x" {
		t.Fatalf("unexpected generic grid rendering: %q", got)
	}

	one, _ := grid.FromRawStrings([]string{"z"})
	if got := one.String(); got != "z" {
		t.Fatalf("unexpected 1x1 rendering: %q", got)
	}

	var nilGrid *grid.Grid[int]
	if got := nilGrid.String(); got != "" {
		t.Fatalf("expected empty rendering for nil grid, got %q", got)
	}
}

func TestPad(t *testing.T) {
	g, _ := grid.NewWithFunc(2, 3, func(r, c int) int { return r*3 + c + 1 })

	padded, err := g.Pad(1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if padded.Rows() != 4 || padded.Cols() != 5 {
		t.Fatalf("expected 4x5, got %dx%d", padded.Rows(), padded.Cols())
	}
	if padded.MustAt(grid.Point{Row: 1, Col: 1}) != 1 || padded.MustAt(grid.Point{Row: 2, Col: 3}) != 6 {
		t.Fatalf("expected original contents shifted by 1:\n%s", padded.String())
	}
	if padded.MustAt(grid.Point{Row: 0, Col: 0}) != 0 || padded.MustAt(grid.Point{Row: 3, Col: 4}) != 0 {
		t.Fatal("expected border to be filled with pad value")
	}
	if g.MustAt(grid.Point{Row: 0, Col: 0}) != 1 {
		t.Fatal("expected Pad not to modify the receiver")
	}

	clone, err := g.Pad(0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !clone.Equal(g) {
		t.Fatal("expected Pad(0) to equal Clone")
	}

	filled, err := g.Pad(2, 9)
	if err != nil {
		t.Fatal(err)
	}
	if filled.Rows() != 6 || filled.Cols() != 7 || filled.Count(9) != 6*7-2*3 {
		t.Fatalf("unexpected Pad(2): %dx%d with %d fill cells", filled.Rows(), filled.Cols(), filled.Count(9))
	}

	if _, err := g.Pad(-1, 0); err == nil {
		t.Fatal("expected error for negative padding")
	}
	if _, err := g.Pad(math.MaxInt/2, 0); !errors.Is(err, grid.ErrInvalidDimensions) {
		t.Fatalf("expected ErrInvalidDimensions on overflow, got %v", err)
	}

	var nilGrid *grid.Grid[int]
	p, err := nilGrid.Pad(1, 0)
	if p != nil || err != nil {
		t.Fatalf("expected (nil, nil) for nil grid, got (%v, %v)", p, err)
	}
}

func TestFloodFill(t *testing.T) {
	pattern := []string{
		".#.",
		"#..",
		"..#",
	}
	g, _ := grid.FromRawStrings(pattern)

	if n := g.FloodFill(grid.Point{Row: 2, Col: 1}, '.', 'o'); n != 5 {
		t.Fatalf("expected 5 cells filled, got %d:\n%s", n, g.String())
	}
	for _, p := range []grid.Point{{Row: 0, Col: 2}, {Row: 1, Col: 1}, {Row: 1, Col: 2}, {Row: 2, Col: 0}, {Row: 2, Col: 1}} {
		if !g.Is(p, 'o') {
			t.Fatalf("expected %v to be filled", p)
		}
	}
	if !g.Is(grid.Point{Row: 0, Col: 0}, '.') {
		t.Fatal("expected 4-connected fill not to cross walls diagonally")
	}

	isolated, _ := grid.FromRawStrings(pattern)
	if n := isolated.FloodFill(grid.Point{Row: 0, Col: 0}, '.', '#'); n != 1 {
		t.Fatalf("expected isolated region of 1 cell, got %d", n)
	}

	full, _ := grid.NewWithFill(3, 3, byte('.'))
	if n := full.FloodFill(grid.Point{Row: 0, Col: 0}, '.', '#'); n != 9 || full.Count('#') != 9 {
		t.Fatalf("expected whole grid fill, got %d", n)
	}

	if n := full.FloodFill(grid.Point{Row: 0, Col: 0}, '.', '#'); n != 0 {
		t.Fatal("expected target == fill to be a no-op")
	}
	if n := full.FloodFill(grid.Point{Row: 0, Col: 0}, '.', 'x'); n != 0 {
		t.Fatal("expected start cell != target to fill nothing")
	}
	if n := full.FloodFill(grid.Point{Row: -1, Col: 0}, '.', 'x'); n != 0 {
		t.Fatal("expected OOB start to fill nothing")
	}

	var nilGrid *grid.Grid[byte]
	if n := nilGrid.FloodFill(grid.Point{}, '.', '#'); n != 0 {
		t.Fatal("expected nil grid FloodFill to be a no-op")
	}
}

func TestCountRegions(t *testing.T) {
	g, _ := grid.FromRawStrings([]string{
		".#.",
		"#..",
		"..#",
	})
	if n := g.CountRegions('.'); n != 2 {
		t.Fatalf("expected 2 '.' regions, got %d", n)
	}
	if n := g.CountRegions('#'); n != 3 {
		t.Fatalf("expected 3 '#' regions (diagonals not connected), got %d", n)
	}

	diag, _ := grid.FromRawStrings([]string{"#.", ".#"})
	if n := diag.CountRegions('#'); n != 2 {
		t.Fatalf("expected diagonal cells to be separate regions, got %d", n)
	}

	uniform, _ := grid.NewWithFill(2, 2, byte('x'))
	if n := uniform.CountRegions('x'); n != 1 {
		t.Fatalf("expected 1 region, got %d", n)
	}
	if n := uniform.CountRegions('z'); n != 0 {
		t.Fatalf("expected 0 regions for absent value, got %d", n)
	}
	if !uniform.Equal(func() *grid.Grid[byte] { c, _ := grid.NewWithFill(2, 2, byte('x')); return c }()) {
		t.Fatal("expected CountRegions not to modify the grid")
	}

	var nilGrid *grid.Grid[byte]
	if n := nilGrid.CountRegions('.'); n != 0 {
		t.Fatal("expected nil grid to have no regions")
	}
}

func TestCountSequence(t *testing.T) {
	horiz, _ := grid.FromRawStrings([]string{"XMAS"})
	if n := horiz.CountSequence([]byte("XMAS")); n != 1 {
		t.Fatalf("expected 1 horizontal match, got %d", n)
	}

	overlap, _ := grid.FromRawStrings([]string{"abab"})
	// (0,0)->Right, (0,2)->Right, and (0,2)->Left all read "ab" forward.
	if n := overlap.CountSequence([]byte("ab")); n != 3 {
		t.Fatalf("expected 3 directional matches, got %d", n)
	}
	palindrome, _ := grid.FromRawStrings([]string{"aaa"})
	if n := palindrome.CountSequence([]byte("aa")); n != 4 {
		t.Fatalf("expected each adjacent pair to match in both directions for a palindrome, got %d", n)
	}

	diag, _ := grid.FromRawStrings([]string{"ab.", ".b.", "..b"})
	if n := diag.CountSequence([]byte("ab")); n != 2 {
		t.Fatalf("expected 1 horizontal + 1 diagonal match, got %d", n)
	}

	vert, _ := grid.FromRawStrings([]string{"a.", "b.", "b."})
	if n := vert.CountSequence([]byte("ab")); n != 1 {
		t.Fatalf("expected 1 vertical match, got %d", n)
	}
	if n := vert.CountSequence([]byte("ba")); n != 1 {
		t.Fatalf("expected reversed sequence to count as its own word, got %d", n)
	}

	if n := overlap.CountSequence([]byte{'a'}); n != overlap.Count('a') {
		t.Fatalf("expected single-element sequence to count once per cell, got %d vs %d", n, overlap.Count('a'))
	}

	if n := horiz.CountSequence([]byte("XMASH")); n != 0 {
		t.Fatalf("expected sequence longer than the grid to find nothing, got %d", n)
	}
	if n := horiz.CountSequence(nil); n != 0 {
		t.Fatalf("expected empty sequence to find nothing, got %d", n)
	}

	var nilGrid *grid.Grid[byte]
	if n := nilGrid.CountSequence([]byte("a")); n != 0 {
		t.Fatal("expected nil grid CountSequence to be 0")
	}
}

func TestFormattingOfErrors(t *testing.T) {
	_, err := grid.FromSlice([][]int{{1}, {2, 3}})
	if err == nil || !errors.Is(err, grid.ErrRaggedRows) {
		t.Fatalf("expected ErrRaggedRows, got %v", err)
	}
	if want := "grid rows must all have the same length: row 1 has length 2, expected 1"; err.Error() != want {
		t.Fatalf("unexpected error text: %q", err.Error())
	}

	_, err = grid.FromSlice([][]int{{}, {}})
	if err == nil || !errors.Is(err, grid.ErrInvalidDimensions) {
		t.Fatalf("expected ErrInvalidDimensions, got %v", err)
	}

	_, err = grid.FromBytes([]byte("ab\ncd\ne"))
	if err == nil || !errors.Is(err, grid.ErrRaggedRows) {
		t.Fatalf("expected ErrRaggedRows, got %v", err)
	}
	if want := "grid rows must all have the same length: row 2 has length 1, expected 2"; err.Error() != want {
		t.Fatalf("unexpected error text: %q", err.Error())
	}
}
