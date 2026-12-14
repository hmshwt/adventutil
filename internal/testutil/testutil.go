// Package testutil provides shared helpers for the adventutil test suites.
// It is internal: it is not part of the library's public API.
package testutil

import "testing"

// MustPanic fails the test when fn does not panic.
func MustPanic(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatalf("%s: expected panic", name)
		}
	}()
	fn()
}

// AssertZeroAllocs fails the test when fn allocates.
func AssertZeroAllocs(t *testing.T, name string, fn func()) {
	t.Helper()
	if allocs := testing.AllocsPerRun(100, fn); allocs > 0 {
		t.Errorf("%s allocated %.2f times per run, expected 0", name, allocs)
	}
}
