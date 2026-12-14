// Package dbg provides tiny interactive debugging helpers for conceptualizing
// puzzle loops, for when a full debugger is more than you need.
//
// These helpers read from stdin and are meant for interactive runs only;
// they are deliberately untested. Never call them from tests or benchmarks.
package dbg

import (
	"bufio"
	"fmt"
	"os"
)

var (
	in   = bufio.NewReader(os.Stdin)
	skip = false
)

// LoopBreakPoint pauses execution inside a loop until you deactivate it: it prints a
// prompt, waits for a line of input, and continues immediately. Typing any
// non-empty line (then Enter) deactivates all future pauses for the rest of
// the run; pressing just Enter keeps pausing. EOF (piped or non-interactive
// stdin) deactivates too, so scripted runs never hang.
//
// Place it as the first statement inside a loop body to step through
// iterations by hand:
//
//	for cur := start; cur != nil; cur = cur.Next {
//	    dbg.LoopBreakPoint()
//	    cur = step(cur)
//	}
func LoopBreakPoint() {
	if skip {
		return
	}
	fmt.Print("\n__LOOP__DEBUGGER__(Press any key and then enter to deactivate)")
	val, _ := in.ReadString('\n')
	if val != "\n" {
		skip = true
	}
}
