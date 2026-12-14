package graph_test

// graph pins no zero-allocation cases on purpose: a search builds result
// maps, order slices, and path structures, so its allocations are
// construction costs by design, not per-state overhead. graph_bench_test.go
// documents them (a full 140x140 flood is ~330 allocs, all in the results).
