// Package flags provides the standard puzzle-run flags shared by experiment
// mains: -p1 and -p2 select the part to solve, -s switches to the sample
// input, -v enables verbose output. Every puzzle main starts the same way:
//
//	f := flags.Parse()
//	input := "input.txt"
//	if f.Sample {
//		input = "sample.txt"
//	}
//	lines := parse.Lines(input)
//	f.Run(
//		func() { fmt.Println("part 1:", part1(lines)) },
//		func() { fmt.Println("part 2:", part2(lines)) },
//	)
//
// Unknown flags print usage and exit (flag.ExitOnError), which is the right
// behavior for a CLI but means tests should call ParseArgs instead of Parse.
package flags

import (
	"flag"
	"os"
)

// Flags holds the parsed puzzle-run flags. Args carries the positional
// arguments left after flag parsing, typically input paths.
type Flags struct {
	Sample  bool
	Verbose bool
	P1      bool
	P2      bool
	Args    []string
}

// Parse parses the puzzle-run flags from os.Args.
func Parse() Flags {
	return ParseArgs(os.Args[1:])
}

// ParseArgs parses the puzzle-run flags from args, the argument list
// without the program name. Unknown flags exit with usage, like any CLI.
func ParseArgs(args []string) Flags {
	fs := flag.NewFlagSet("puzzle", flag.ExitOnError)
	var f Flags
	fs.BoolVar(&f.P1, "p1", false, "run part 1")
	fs.BoolVar(&f.P2, "p2", false, "run part 2")
	fs.BoolVar(&f.Sample, "s", false, "use the sample input")
	fs.BoolVar(&f.Verbose, "v", false, "verbose output")
	fs.Parse(args)
	f.Args = fs.Args()
	return f
}

// Run calls p1 when part 1 is selected (-p1) and p2 when part 2 is (-p2).
// With neither flag both run in order, the full-solve default; with both,
// both run.
func (f Flags) Run(p1, p2 func()) {
	both := !f.P1 && !f.P2
	if f.P1 || both {
		p1()
	}
	if f.P2 || both {
		p2()
	}
}
