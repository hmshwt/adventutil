package aumath_test

import (
	"testing"

	"go.krafteer.com/adventutil/aumath"
	"go.krafteer.com/adventutil/internal/testutil"
)

// zeroAllocCases is the single source of truth for aumath's zero-allocation
// claims: TestZeroAllocations enforces it and TestZeroAllocDocs publishes it.
var zeroAllocCases = []testutil.AllocCase{
	{Name: "Digit", Scenario: "base-10, place 4 from the left", Fn: func() {
		aumath.Digit(9876654, 10, 4)
	}},
	{Name: "Digit out of range", Scenario: "place past the number's length", Fn: func() {
		aumath.Digit(9876654, 10, 12)
	}},
	{Name: "DigitFromRight", Scenario: "base-10, place 4 from the units digit", Fn: func() {
		aumath.DigitFromRight(9876654, 10, 4)
	}},
	{Name: "GCD", Scenario: "three arguments", Fn: func() {
		aumath.GCD(12, 18, 30)
	}},
	{Name: "LCM", Scenario: "three arguments", Fn: func() {
		aumath.LCM(2, 3, 4)
	}},
	{Name: "ModPow", Scenario: "2^64 mod 1e9+7 in int64 intermediates", Fn: func() {
		aumath.ModPow(2, 64, 1_000_000_007)
	}},
}

func TestZeroAllocations(t *testing.T) {
	testutil.RunAllocCases(t, zeroAllocCases)
}

func TestZeroAllocDocs(t *testing.T) {
	testutil.CheckAllocDocs(t, "aumath", zeroAllocCases, "zero_alloc.golden.md")
}
