package flags_test

import (
	"slices"
	"testing"

	"go.krafteer.com/adventutil/flags"
)

func TestParseArgs(t *testing.T) {
	f := flags.ParseArgs(nil)
	if f.Sample || f.Verbose || f.P1 || f.P2 || len(f.Args) != 0 {
		t.Fatalf("expected all defaults off, got %+v", f)
	}

	f = flags.ParseArgs([]string{"-p1", "-v", "-s", "input.txt"})
	if !f.P1 || f.P2 || !f.Sample || !f.Verbose {
		t.Fatalf("unexpected flags: %+v", f)
	}
	if len(f.Args) != 1 || f.Args[0] != "input.txt" {
		t.Fatalf("expected positional input path, got %v", f.Args)
	}

	f = flags.ParseArgs([]string{"-p2"})
	if !f.P2 || f.P1 || f.Sample || f.Verbose || len(f.Args) != 0 {
		t.Fatalf("unexpected flags: %+v", f)
	}

	// Parsing stops at the first positional argument, like stdlib flag:
	// everything after it stays positional, flags included.
	f = flags.ParseArgs([]string{"a.txt", "-p1", "b.txt"})
	if f.P1 || !slices.Equal(f.Args, []string{"a.txt", "-p1", "b.txt"}) {
		t.Fatalf("expected all three arguments to stay positional, got %+v", f)
	}
}

func TestRun(t *testing.T) {
	var ran []string
	run1 := func() { ran = append(ran, "p1") }
	run2 := func() { ran = append(ran, "p2") }

	flags.ParseArgs(nil).Run(run1, run2)
	if !slices.Equal(ran, []string{"p1", "p2"}) {
		t.Fatalf("expected both parts by default, got %v", ran)
	}

	ran = nil
	flags.ParseArgs([]string{"-p1"}).Run(run1, run2)
	if !slices.Equal(ran, []string{"p1"}) {
		t.Fatalf("expected only part 1, got %v", ran)
	}

	ran = nil
	flags.ParseArgs([]string{"-p2"}).Run(run1, run2)
	if !slices.Equal(ran, []string{"p2"}) {
		t.Fatalf("expected only part 2, got %v", ran)
	}

	ran = nil
	flags.ParseArgs([]string{"-p1", "-p2"}).Run(run1, run2)
	if !slices.Equal(ran, []string{"p1", "p2"}) {
		t.Fatalf("expected both parts when both flags given, got %v", ran)
	}
}
