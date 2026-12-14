package walk_test

// walk pins no zero-allocation cases on purpose: traversals allocate their
// memo tables and the values they return, and per-node allocations are
// dominated by the caller's children callback returning fresh slices.
// walk_bench_test.go documents the costs.
