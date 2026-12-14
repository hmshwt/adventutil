package main

import (
	"os"
	"strings"
	"testing"

	"go.krafteer.com/adventutil/grid"
)

const exampleMap = `....#.....
.........#
..........
..#.......
.......#..
..........
.#..^.....
........#.
#.........
......#...`

func TestGuardExample(t *testing.T) {
	g, err := grid.FromRawStrings(strings.Split(exampleMap, "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := countGuardPositions(g); got != 41 {
		t.Fatalf("expected 41 patrol positions, got %d", got)
	}
	if got := countLoopObstructions(g); got != 6 {
		t.Fatalf("expected 6 loop obstructions, got %d", got)
	}
}

func TestGuardFullInput(t *testing.T) {
	raw, err := os.ReadFile("input2.txt")
	if err != nil {
		t.Fatal(err)
	}
	g, err := grid.FromBytes(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got := countGuardPositions(g); got != 4515 {
		t.Fatalf("part 1: expected 4515, got %d", got)
	}
	if got := countLoopObstructions(g); got != 1309 {
		t.Fatalf("part 2: expected 1309, got %d", got)
	}
}
