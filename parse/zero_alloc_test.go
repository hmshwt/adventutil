package parse_test

import (
	"testing"

	"go.krafteer.com/adventutil/internal/testutil"
	"go.krafteer.com/adventutil/parse"
)

// zeroAllocCases is the single source of truth for parse's zero-allocation
// claims: TestZeroAllocations enforces it and TestZeroAllocDocs publishes it.
var zeroAllocCases = []testutil.AllocCase{
	{Name: "Must", Scenario: "non-error value pass-through", Fn: func() {
		_ = parse.Must(1, nil)
	}},
	{Name: "MustAtoi", Scenario: "valid base-10 integer", Fn: func() {
		_ = parse.MustAtoi("123456")
	}},
	{Name: "MustByteToDigit", Scenario: "digit byte", Fn: func() {
		_ = parse.MustByteToDigit('7')
	}},
}

func TestZeroAllocations(t *testing.T) {
	testutil.RunAllocCases(t, zeroAllocCases)
}

func TestZeroAllocDocs(t *testing.T) {
	testutil.CheckAllocDocs(t, "parse", zeroAllocCases, "zero_alloc.golden.md")
}
