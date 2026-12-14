package main

import (
	"strings"
	"testing"

	"go.krafteer.com/adventutil/parse"
)

// accInstruction is one line of the accumulator program in acc_program.txt.
// The two line shapes are "acc = acc + N [if acc <op> K]" and
// "acc = N - acc [if acc <op> K]" with <op> one of < and >.
type accInstruction struct {
	add       bool
	value     int
	hasCond   bool
	condOp    byte
	condValue int
}

func parseAccInstruction(line string) accInstruction {
	fields := strings.Fields(line)
	if len(fields) < 5 || fields[0] != "acc" || fields[1] != "=" {
		panic("unparseable instruction: " + line)
	}
	ins := accInstruction{add: fields[2] == "acc"}
	if ins.add {
		if fields[3] != "+" {
			panic("unparseable instruction: " + line)
		}
		ins.value = parse.MustAtoi(fields[4])
	} else {
		if fields[3] != "-" || fields[4] != "acc" {
			panic("unparseable instruction: " + line)
		}
		ins.value = parse.MustAtoi(fields[2])
	}
	if len(fields) > 5 {
		if len(fields) != 9 || fields[5] != "if" || fields[6] != "acc" ||
			(fields[7] != "<" && fields[7] != ">") {
			panic("unparseable instruction: " + line)
		}
		ins.hasCond = true
		ins.condOp = fields[7][0]
		ins.condValue = parse.MustAtoi(fields[8])
	}
	return ins
}

// TestAccProgram runs the accumulator program end to end against the public
// API, freezing the parse surface (Lines file handling, MustAtoi on signed
// and explicit-signed tokens) plus the stdlib splitting pattern the parse
// package is built to complement. Hand-traced expectations: 8 of the 12
// instructions apply and the final accumulator is 2438.
func TestAccProgram(t *testing.T) {
	lines := parse.Lines("acc_program.txt")
	if len(lines) != 12 {
		t.Fatalf("expected 12 instructions, got %d", len(lines))
	}

	acc := 0
	applied := 0
	for _, line := range lines {
		ins := parseAccInstruction(line)
		if ins.hasCond {
			if ins.condOp == '<' && acc >= ins.condValue {
				continue
			}
			if ins.condOp == '>' && acc <= ins.condValue {
				continue
			}
		}
		if ins.add {
			acc += ins.value
		} else {
			acc = ins.value - acc
		}
		applied++
	}

	if acc != 2438 {
		t.Fatalf("expected final acc 2438, got %d", acc)
	}
	if applied != 8 {
		t.Fatalf("expected 8 applied instructions, got %d", applied)
	}
}
