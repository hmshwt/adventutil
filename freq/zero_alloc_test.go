package freq_test

import (
	"testing"

	"go.krafteer.com/adventutil/freq"
	"go.krafteer.com/adventutil/internal/testutil"
)

// zeroAllocCases is the single source of truth for freq's zero-allocation
// claims: TestZeroAllocations enforces it and TestZeroAllocDocs publishes it.
func buildZeroAllocCases() []testutil.AllocCase {
	counts := freq.Count([]byte("abracadabra"))

	// The no-skip path is the common hot path and must not build the skip set.
	return []testutil.AllocCase{
		{Name: "Max no skip", Scenario: "pick the most frequent value", Fn: func() {
			_, _ = freq.Max(counts)
		}},
		{Name: "Min no skip", Scenario: "pick the least frequent value", Fn: func() {
			_, _ = freq.Min(counts)
		}},
	}
}

var zeroAllocCases = buildZeroAllocCases()

func TestZeroAllocations(t *testing.T) {
	testutil.RunAllocCases(t, zeroAllocCases)
}

func TestZeroAllocDocs(t *testing.T) {
	testutil.CheckAllocDocs(t, "freq", zeroAllocCases, "zero_alloc.golden.md")
}
