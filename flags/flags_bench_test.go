package flags_test

import (
	"testing"

	"go.krafteer.com/adventutil/flags"
)

func BenchmarkParseArgs(b *testing.B) {
	args := []string{"-p1", "-v", "-s", "input.txt"}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = flags.ParseArgs(args)
	}
}

func BenchmarkRun(b *testing.B) {
	f := flags.ParseArgs([]string{"-p1"})
	p1 := func() {}
	p2 := func() {}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		f.Run(p1, p2)
	}
}
