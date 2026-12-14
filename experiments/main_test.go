package main

import (
	"os"
	"strings"
	"testing"

	"go.krafteer.com/adventutil/grid"
)

func gridFrom(t *testing.T, s string) *grid.Grid[byte] {
	t.Helper()
	g, err := grid.FromRawStrings(strings.Split(strings.TrimPrefix(s, "\n"), "\n"))
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestPart1Examples(t *testing.T) {
	oneSquare := []string{
		"#...#\n.....\n.....\n.....\n#...#",
		".#..#\n.....\n.....\n.#..#\n.....",
		".....\n.....\n.##..\n.##..\n.....",
		"#.###\n.##.#\n##.##\n.#.#.\n.##.#",
	}
	twoSquares := []string{
		"#..#\n.##.\n.##.\n#..#",
		"#...#\n.....\n..#.#\n.....\n#.#.#",
	}
	for _, s := range oneSquare {
		if got := countAlignedSquares(gridFrom(t, s)); got != 1 {
			t.Fatalf("expected 1 square in %q, got %d", s, got)
		}
	}
	for _, s := range twoSquares {
		if got := countAlignedSquares(gridFrom(t, s)); got != 2 {
			t.Fatalf("expected 2 squares in %q, got %d", s, got)
		}
	}
	if got := countAlignedSquares(gridFrom(t, "#.#.#\n.....\n#.#.#\n.....\n#.#.#")); got != 5 {
		t.Fatalf("expected 5 squares, got %d", got)
	}
	if got := countAlignedSquares(gridFrom(t, "#####\n#####\n#####\n#####\n#####")); got != 30 {
		t.Fatalf("expected 30 squares, got %d", got)
	}
}

func TestPart2Examples(t *testing.T) {
	oneSquare := []string{
		"#...#\n.....\n.....\n.....\n#...#",
		".#...\n....#\n.....\n#....\n...#.",
		"..#..\n.....\n#...#\n.....\n..#..",
		"....#..\n.......\n#......\n.......\n......#\n.......\n..#....",
	}
	sixSquares := []string{
		"#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#",
		"..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..",
	}
	for _, s := range oneSquare {
		if got := countRotatedSquares(gridFrom(t, s)); got != 1 {
			t.Fatalf("expected 1 square in %q, got %d", s, got)
		}
	}
	for _, s := range sixSquares {
		if got := countRotatedSquares(gridFrom(t, s)); got != 6 {
			t.Fatalf("expected 6 squares in %q, got %d", s, got)
		}
	}
	if got := countRotatedSquares(gridFrom(t, "#.###\n.##.#\n##.##\n.#.#.\n.##.#")); got != 5 {
		t.Fatalf("expected 5 squares, got %d", got)
	}
	if got := countRotatedSquares(gridFrom(t, strings.Repeat("#######\n", 6)+"#######")); got != 196 {
		t.Fatalf("expected 196 squares, got %d", got)
	}
}

func TestFullInput(t *testing.T) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		t.Fatal(err)
	}
	g, err := grid.FromBytes(raw)
	if err != nil {
		t.Fatal(err)
	}
	if g.Rows() != 141 || g.Cols() != 141 || g.Count('#') != 1690 {
		t.Fatalf("unexpected grid shape: %dx%d with %d trees", g.Rows(), g.Cols(), g.Count('#'))
	}
	if got := countAlignedSquares(g); got != 427 {
		t.Fatalf("part 1: expected 427, got %d", got)
	}
	if got := countRotatedSquares(g); got != 2675 {
		t.Fatalf("part 2: expected 2675, got %d", got)
	}
}
