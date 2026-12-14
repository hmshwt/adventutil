// Command experiments solves the puzzles in experiments/puzzle*.txt using the
// adventutil/grid library (see main_test.go for worked examples).
//
// Usage: go run ./experiments [path-to-input]
package main

import (
	"fmt"
	"os"

	"go.krafteer.com/adventutil/grid"
)

func main() {
	if err := runDay3("experiments/input.txt"); err != nil {
		fmt.Fprintln(os.Stderr, "day 3:", err)
		os.Exit(1)
	}
	if err := runDay6("experiments/input2.txt"); err != nil {
		fmt.Fprintln(os.Stderr, "day 6:", err)
		os.Exit(1)
	}
}

func runDay3(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	g, err := grid.FromBytes(raw)
	if err != nil {
		return err
	}
	fmt.Printf("day 3 (foggy forest) %dx%d, %d trees\n", g.Rows(), g.Cols(), g.Count('#'))
	fmt.Println("  part 1 (axis-aligned squares):", countAlignedSquares(g))
	fmt.Println("  part 2 (any-rotation squares):", countRotatedSquares(g))
	return nil
}

func runDay6(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	g, err := grid.FromBytes(raw)
	if err != nil {
		return err
	}
	fmt.Printf("day 6 (guard gallivant) %dx%d\n", g.Rows(), g.Cols())
	fmt.Println("  part 1 (patrol positions):", countGuardPositions(g))
	fmt.Println("  part 2 (loop obstructions):", countLoopObstructions(g))
	return nil
}

// countAlignedSquares counts grid-aligned squares whose four corners are
// trees. Enumerate row pairs (r1, r2) with distance d; a square of side d
// needs trees at columns c and c+d in both rows.
func countAlignedSquares(g *grid.Grid[byte]) int {
	rows := make([][]byte, g.Rows())
	for r := range rows {
		rows[r] = g.MustRowAt(r)
	}
	count := 0
	for r1 := range rows {
		for r2 := r1 + 1; r2 < len(rows); r2++ {
			d := r2 - r1
			upper, lower := rows[r1], rows[r2]
			for c := 0; c+d < len(upper); c++ {
				if upper[c] == '#' && upper[c+d] == '#' && lower[c] == '#' && lower[c+d] == '#' {
					count++
				}
			}
		}
	}
	return count
}

// countRotatedSquares counts squares at any rotation. A rotated square is
// described by a corner p and an edge vector u (any nonzero integer vector);
// the other edge is v = u rotated 90 degrees, giving corners p, p+u, p+v,
// p+u+v. Enumerating ordered tree pairs (p, p+u) counts every square once
// per corner (exactly 4 times), so the total is divided by 4.
func countRotatedSquares(g *grid.Grid[byte]) int {
	trees := g.FindAll('#')
	count := 0
	for _, p := range trees {
		for _, q := range trees {
			u := q.Sub(p)
			if u == (grid.Point{}) {
				continue
			}
			v := grid.Point{Row: -u.Col, Col: u.Row}
			if g.Is(p.Add(v), '#') && g.Is(p.Add(u).Add(v), '#') {
				count++
			}
		}
	}
	return count / 4
}
