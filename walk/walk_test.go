package walk_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"go.krafteer.com/adventutil/freq"
	"go.krafteer.com/adventutil/walk"
)

// tree:
//
//	  a
//	 / \
//	b   c
//	|
//	d
var treeChildren = map[string][]string{
	"a": {"b", "c"},
	"b": {"d"},
	"c": {},
	"d": {},
}

func treeKids(n string) []string { return treeChildren[n] }

func TestPre(t *testing.T) {
	var got []string
	if err := walk.Pre([]string{"a"}, treeKids, func(n string) { got = append(got, n) }); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"a", "b", "d", "c"}) {
		t.Fatalf("unexpected preorder: %v", got)
	}
}

func TestPost(t *testing.T) {
	var got []string
	if err := walk.Post([]string{"a"}, treeKids, func(n string) { got = append(got, n) }); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"d", "b", "c", "a"}) {
		t.Fatalf("unexpected postorder: %v", got)
	}
}

var binary = map[string][]string{
	"a": {"b", "c"},
	"b": {"d", "e"},
	"c": {},
	"d": {},
	"e": {},
}

func TestIn(t *testing.T) {
	var got []string
	if err := walk.In("a", func(n string) []string { return binary[n] }, func(n string) { got = append(got, n) }); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"d", "b", "e", "a", "c"}) {
		t.Fatalf("unexpected inorder: %v", got)
	}
}

func TestSharedNodesProcessedOnce(t *testing.T) {
	// Both roots reference x; x must still be processed exactly once.
	dag := map[string][]string{
		"a": {"x"},
		"b": {"x"},
		"x": {},
	}
	kids := func(n string) []string { return dag[n] }

	var pre []string
	if err := walk.Pre([]string{"a", "b", "x"}, kids, func(n string) { pre = append(pre, n) }); err != nil {
		t.Fatal(err)
	}
	if freq.Count(pre)["x"] != 1 {
		t.Fatalf("expected x processed once, got %v", pre)
	}

	topo, err := walk.Topo([]string{"a", "b"}, kids)
	if err != nil {
		t.Fatal(err)
	}
	if freq.Count(topo)["x"] != 1 {
		t.Fatalf("expected x in topo output once, got %v", topo)
	}
}

func TestCycle(t *testing.T) {
	cyclic := map[string][]string{
		"a": {"b"},
		"b": {"c"},
		"c": {"a"},
	}
	kids := func(n string) []string { return cyclic[n] }

	for _, tc := range []struct {
		name string
		err  error
	}{
		{"Pre", walk.Pre([]string{"a"}, kids, func(string) {})},
		{"Post", walk.Post([]string{"a"}, kids, func(string) {})},
		{"In", walk.In("a", kids, func(string) {})},
		{"Topo", func() error { _, err := walk.Topo([]string{"a"}, kids); return err }()},
		{"Evaluate", func() error {
			_, err := walk.Evaluate("a", kids, func(n string, vals []int) int { return 0 })
			return err
		}()},
		{"Evaluate child cycle", func() error {
			// The cycle sits below an otherwise value-producing node.
			withValues := map[string][]string{
				"n": {"1", "2"},
				"1": {"2"},
				"2": {"1"},
			}
			_, err := walk.Evaluate("n", func(s string) []string { return withValues[s] }, func(s string, vals []int) int { return 0 })
			return err
		}()},
	} {
		if !errors.Is(tc.err, walk.ErrCycle) {
			t.Fatalf("%s: expected ErrCycle, got %v", tc.name, tc.err)
		}
	}

	err := walk.Pre([]string{"a"}, kids, func(string) {})
	if !strings.Contains(err.Error(), "a -> b -> c -> a") {
		t.Fatalf("expected chain in cycle message, got %v", err)
	}
}

func TestNilVisitValidates(t *testing.T) {
	if err := walk.Pre([]string{"a"}, treeKids, nil); err != nil {
		t.Fatalf("expected acyclic validation to pass, got %v", err)
	}
	cyclic := map[string][]string{"a": {"b"}, "b": {"a"}}
	if err := walk.Post([]string{"a"}, func(n string) []string { return cyclic[n] }, nil); !errors.Is(err, walk.ErrCycle) {
		t.Fatalf("expected nil visit to still detect cycles, got %v", err)
	}
}

func TestTopo(t *testing.T) {
	deps := map[string][]string{
		"build": {"src", "toolchain"},
		"src":   {"toolchain"},
		"test":  {"build"},
	}
	kids := func(n string) []string { return deps[n] }

	got, err := walk.Topo([]string{"test", "build"}, kids)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"toolchain", "src", "build", "test"}) {
		t.Fatalf("unexpected topo order: %v", got)
	}
}

func TestEvaluate(t *testing.T) {
	// Monkey-math shape: literals yell numbers, operations combine the
	// already-yelled child values.
	literals := map[string]int{"x": 2, "y": 3, "z": 4}
	ops := map[string]func([]int) int{
		"mul": func(v []int) int { return v[0] * v[1] },
		"add": func(v []int) int { return v[0] + v[1] },
	}
	kids := map[string][]string{
		"mul": {"x", "add"},
		"add": {"y", "z"},
	}

	calls := map[string]int{}
	value, err := walk.Evaluate("mul", func(n string) []string { return kids[n] },
		func(n string, vals []int) int {
			calls[n]++
			if lit, ok := literals[n]; ok {
				if len(vals) != 0 {
					t.Fatalf("expected leaf %s to get no values, got %v", n, vals)
				}
				return lit
			}
			return ops[n](vals)
		})
	if err != nil {
		t.Fatal(err)
	}
	// x * (y + z) = 2 * 7 = 14
	if value != 14 {
		t.Fatalf("expected 14, got %d", value)
	}
	for n := range calls {
		if calls[n] != 1 {
			t.Fatalf("expected compute called exactly once for %s, got %d", n, calls[n])
		}
	}
}

func TestEvaluateSharedSubexpression(t *testing.T) {
	// "double" is referenced from two places but computed once.
	kids := map[string][]string{
		"sum":    {"left", "right"},
		"left":   {"double"},
		"right":  {"double"},
		"double": {"base"},
		"base":   {},
	}
	value, err := walk.Evaluate("sum", func(n string) []string { return kids[n] },
		func(n string, vals []int) int {
			switch n {
			case "base":
				return 5
			case "double":
				return vals[0] * 2
			case "left", "right":
				return vals[0] // pass the shared dependency through
			default: // sum combines both
				return vals[0] + vals[1]
			}
		})
	if err != nil {
		t.Fatal(err)
	}
	if value != 20 {
		t.Fatalf("expected (5*2)+(5*2) = 20, got %d", value)
	}
}

func TestEmptyRoots(t *testing.T) {
	called := false
	if err := walk.Pre(nil, treeKids, func(string) { called = true }); err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("expected no visits for empty roots")
	}

	value, err := walk.Evaluate("lone", func(string) []string { return nil }, func(n string, vals []int) int {
		if len(vals) != 0 {
			t.Fatalf("expected leaf to receive no values, got %v", vals)
		}
		return 7
	})
	if err != nil || value != 7 {
		t.Fatalf("expected leaf evaluation 7, got %d, %v", value, err)
	}
}

func TestDuplicateChild(t *testing.T) {
	// "a+a": the same child listed twice must not look like a cycle.
	kids := func(n string) []string {
		if n == "sum" {
			return []string{"x", "x"}
		}
		return nil
	}
	value, err := walk.Evaluate("sum", kids,
		func(n string, vals []int) int {
			if n == "x" {
				return 3
			}
			return vals[0] + vals[1]
		})
	if err != nil {
		t.Fatal(err)
	}
	if value != 6 {
		t.Fatalf("expected 6, got %d", value)
	}
}
