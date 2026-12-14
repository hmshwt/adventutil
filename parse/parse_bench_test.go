package parse_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.krafteer.com/adventutil/parse"
)

func BenchmarkMustAtoi(b *testing.B) {
	values := []string{"123456", "-42", "0", "987654321"}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = parse.MustAtoi(values[b.N%len(values)])
	}
}

func BenchmarkMustByteToDigit(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = parse.MustByteToDigit(byte('0' + b.N%10))
	}
}

func BenchmarkLines(b *testing.B) {
	line := strings.Repeat(".#.#.#.#", 18) + "\r\n"
	content := strings.Repeat(line, 140)
	path := filepath.Join(b.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		lines := parse.Lines(path)
		if len(lines) != 140 {
			b.Fatalf("expected 140 lines, got %d", len(lines))
		}
	}
}

func sensorLine(i int) string {
	return fmt.Sprintf("Sensor at closest beacon is at x=%d, y=%d: closest beacon is at x=%d, y=%d",
		300000+i, 288681+i, 341751+i, 299290+i)
}

func BenchmarkInts(b *testing.B) {
	var sb strings.Builder
	for i := range 200 {
		sb.WriteString(sensorLine(i))
		sb.WriteByte('\n')
	}
	input := sb.String()

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = parse.Ints(input)
	}
}

func BenchmarkIntFields(b *testing.B) {
	row := make([]string, 100)
	for i := range row {
		row[i] = fmt.Sprintf("%d", i*7919%1000-100)
	}
	input := strings.Join(row, " ")

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = parse.IntFields(input)
	}
}

func BenchmarkSplitInts(b *testing.B) {
	row := make([]string, 100)
	for i := range row {
		row[i] = fmt.Sprintf("%d", i*7919%1000-100)
	}
	input := strings.Join(row, ",")

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = parse.SplitInts(input, ",")
	}
}

func BenchmarkFindGroups(b *testing.B) {
	line := "B is +17,-161 from A"
	pattern := `^(\w+) is ([+-]?\d+),([+-]?\d+) from (\w+)$`

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _ = parse.FindGroups(line, pattern)
	}
}

func BenchmarkGroups(b *testing.B) {
	line := "move 1 from 2 to 1"
	pattern := `move (\d+) from (\d+) to (\d+)`

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = parse.Groups(line, pattern)
	}
}

func BenchmarkGroupsAll(b *testing.B) {
	var sb strings.Builder
	for i := range 200 {
		fmt.Fprintf(&sb, "mul(%d,%d)??who cares()mul(%d,%d)", i, i*3, i*7, i*11)
	}
	input := sb.String()

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = parse.GroupsAll(input, `mul\((\d+),(\d+)\)`)
	}
}
