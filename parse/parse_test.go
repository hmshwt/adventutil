package parse_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"go.krafteer.com/adventutil/internal/testutil"
	"go.krafteer.com/adventutil/parse"
)

func TestMust(t *testing.T) {
	if v := parse.Must(42, nil); v != 42 {
		t.Fatalf("expected Must to pass the value through, got %d", v)
	}
	s, err := os.ReadFile("")
	if err == nil {
		t.Fatal("expected ReadFile of empty path to fail")
	}
	testutil.MustPanic(t, "Must on error", func() {
		_ = parse.Must(s, err)
	})
}

func TestMustAtoi(t *testing.T) {
	if v := parse.MustAtoi("42"); v != 42 {
		t.Fatalf("expected 42, got %d", v)
	}
	if v := parse.MustAtoi("-7"); v != -7 {
		t.Fatalf("expected -7, got %d", v)
	}
	testutil.MustPanic(t, "MustAtoi on garbage", func() {
		_ = parse.MustAtoi("abc")
	})
}

func TestMustByteToDigit(t *testing.T) {
	for b := byte('0'); b <= '9'; b++ {
		if v := parse.MustByteToDigit(b); v != int(b-'0') {
			t.Fatalf("expected %d for %q, got %d", b-'0', b, v)
		}
	}
	testutil.MustPanic(t, "MustByteToDigit on letter", func() {
		_ = parse.MustByteToDigit('a')
	})
}

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLines(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    []string
	}{
		{"LF lines", "a\nb\nc\n", []string{"a", "b", "c"}},
		{"no trailing newline", "a\nb", []string{"a", "b"}},
		{"CRLF lines", "a\r\nb\r\n", []string{"a", "b"}},
		{"interior blank preserved", "a\n\nb\n", []string{"a", "", "b"}},
		{"empty file", "", nil},
	}
	for _, tc := range cases {
		got := parse.Lines(writeTemp(t, tc.content))
		if !slices.Equal(got, tc.want) {
			t.Fatalf("%s: expected %q, got %q", tc.name, tc.want, got)
		}
	}
}

func TestLinesPairsWithGrid(t *testing.T) {
	path := writeTemp(t, "12\r\n34\r\n")
	lines := parse.Lines(path)
	if len(lines) != 2 || lines[0] != "12" || lines[1] != "34" {
		t.Fatalf("unexpected lines: %q", lines)
	}
}

func TestLinesPanicsOnMissingFile(t *testing.T) {
	testutil.MustPanic(t, "Lines on missing file", func() {
		_ = parse.Lines(filepath.Join(t.TempDir(), "missing.txt"))
	})
}

func TestInts(t *testing.T) {
	check := func(name, in string, want []int) {
		t.Helper()
		if got := parse.Ints(in); !slices.Equal(got, want) {
			t.Fatalf("%s: Ints(%q) = %v, want %v", name, in, got, want)
		}
	}

	check("sensor line", "Sensor at x=348887, y=288681: closest beacon", []int{348887, 288681})
	check("ranges keep their digits", "2-4,6-8", []int{2, 4, 6, 8})
	check("negative then range", "-2-3", []int{-2, 3})
	check("negatives", "x=-5, y=3", []int{-5, 3})
	check("explicit plus", "B is +17,-161 from A", []int{17, -161})
	check("plus zero", "+0,-0", []int{0, 0})
	check("double sign", "--5", []int{-5})
	check("acc addend", "acc = acc + -8 if acc > 1554", []int{-8, 1554})
	check("lone sign", "-", nil)
	check("no integers", "no digits here!", nil)
	check("empty", "", nil)

	if got := parse.Ints("9876654"); !slices.Equal(got, []int{9876654}) {
		t.Fatalf("Ints of a bare number = %v", got)
	}
}

func TestIntFields(t *testing.T) {
	if got := parse.IntFields("  17 42 99"); !slices.Equal(got, []int{17, 42, 99}) {
		t.Fatalf("IntFields = %v", got)
	}
	if got := parse.IntFields("-1 -2 +3"); !slices.Equal(got, []int{-1, -2, 3}) {
		t.Fatalf("IntFields with signs = %v", got)
	}
	if got := parse.IntFields("   "); got != nil {
		t.Fatalf("expected nil for blank input, got %v", got)
	}
	testutil.MustPanic(t, "IntFields malformed field", func() {
		_ = parse.IntFields("1 x 3")
	})
}

func TestSplitInts(t *testing.T) {
	if got := parse.SplitInts("3,4,3,1,2", ","); !slices.Equal(got, []int{3, 4, 3, 1, 2}) {
		t.Fatalf("SplitInts = %v", got)
	}
	if got := parse.SplitInts("3, 4 ,5", ","); !slices.Equal(got, []int{3, 4, 5}) {
		t.Fatalf("expected parts to be trimmed, got %v", got)
	}
	if got := parse.SplitInts("1 2 3", " "); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("SplitInts with space separator = %v", got)
	}
	testutil.MustPanic(t, "SplitInts malformed part", func() {
		_ = parse.SplitInts("1,x,3", ",")
	})
	testutil.MustPanic(t, "SplitInts empty input", func() {
		_ = parse.SplitInts("", ",")
	})
}

func TestFindGroups(t *testing.T) {
	g, ok := parse.FindGroups("A is at 10606,13707", `^(\w+) is at (-?\d+),(-?\d+)$`)
	if !ok || !slices.Equal(g, []string{"A", "10606", "13707"}) {
		t.Fatalf("FindGroups = %v, %v", g, ok)
	}

	g, ok = parse.FindGroups("SHOVEL is between F and C", `^(\w+) is between (\w+) and (\w+)$`)
	if !ok || !slices.Equal(g, []string{"SHOVEL", "F", "C"}) {
		t.Fatalf("FindGroups between-shape = %v, %v", g, ok)
	}

	if g, ok := parse.FindGroups("no match here", `(\d+) apples`); ok || g != nil {
		t.Fatalf("expected nil and false on no match, got %v, %v", g, ok)
	}

	g, _ = parse.FindGroups("b", `(a)|(b)`)
	if !slices.Equal(g, []string{"", "b"}) {
		t.Fatalf("expected unmatched optional group as empty string, got %v", g)
	}

	testutil.MustPanic(t, "FindGroups bad pattern", func() {
		parse.FindGroups("s", "(")
	})
}

func TestGroups(t *testing.T) {
	g := parse.Groups("B is +17,-161 from A", `^(\w+) is ([+-]?\d+),([+-]?\d+) from (\w+)$`)
	if !slices.Equal(g, []string{"B", "+17", "-161", "A"}) {
		t.Fatalf("Groups = %v", g)
	}
	if v := parse.MustAtoi(g[1]); v != 17 {
		t.Fatalf("expected MustAtoi to accept explicit plus, got %d", v)
	}

	testutil.MustPanic(t, "Groups on no match", func() {
		parse.Groups("nothing", `(\d+) apples`)
	})
	testutil.MustPanic(t, "Groups bad pattern", func() {
		parse.Groups("s", "(")
	})
}

func TestGroupsAll(t *testing.T) {
	mem := "mul(2,3)%@mul(4,5)do_not()mul(10,20)"
	all := parse.GroupsAll(mem, `mul\((\d+),(\d+)\)`)
	if len(all) != 3 || !slices.Equal(all[0], []string{"2", "3"}) || !slices.Equal(all[2], []string{"10", "20"}) {
		t.Fatalf("GroupsAll = %v", all)
	}

	if got := parse.GroupsAll("no tokens", `mul\((\d+),(\d+)\)`); got != nil {
		t.Fatalf("expected nil on zero matches, got %v", got)
	}

	testutil.MustPanic(t, "GroupsAll bad pattern", func() {
		parse.GroupsAll("s", "(")
	})
}
