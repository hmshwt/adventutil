package flags_test

// flags pins no zero-allocation cases: it parses a handful of flags once per
// process, and Parse exits the process on unknown flags, so there is no hot
// path worth pinning.
