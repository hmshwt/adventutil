# caveat.md

Quirks, exceptions, and non-obvious behaviors of `adventutil`, grouped by area.
Each bullet is a fact that can bite you; all are distilled from `AGENTS.md`.

## Grid (dense)

### Mutability

- `FloodFill` and `Apply` **mutate** the receiver.
- `Pad`, `Symmetries`, rotations, and `Clone` return **new** grids.

### `Symmetries`

- Yields all 8 variants even for symmetric input (no dedup); deduplicate with `Equal`.
- Each variant is derived from the previous one _before_ it is yielded → mutating a yielded grid never corrupts later variants (pinned in `TestSymmetries`).

### `Corners`

- Four corners clockwise from top-left; not deduplicated on degenerate dimensions (1x1 yields the same point four times).
- Read values with `At`/`MustAt`.

### `Cardinals` / `Surrounding`

- Return plain structs (zero alloc) for fixed-position inspection; use `Neighbors()` for iteration/filtering.
- `Ok` flags are independent per side; a side of an out-of-bounds point can itself be in bounds.

### `Ray`

- Excludes the start cell unless `.Inclusive()`.
- `.Until(pred)` stops **before** the matching cell.
- `Until`/`UntilValue` compose (typed state; both conditions apply, no last-call-wins).
- `Take(0)` yields nothing; `Take(n<0)` panics; the zero direction panics in `Ray(d)`.

### Neighbor query

- `Neighbors().Cardinals()` after a diagonal `From(...)` resets the start to Top.
- `From(d)` with a direction outside the active set panics.
- `IncludeOutOfBounds` still excludes OOB neighbors from `WhereValue`/`WhereNotValue`; only a custom `Where` sees `Ok=false` entries with zero values.

### `Builder`

- `AddRow` is variadic: pass slices as `AddRow(row...)`.
- Errors latch: after a failing `AddRow`, later calls are no-ops and `Build()` returns the first error.

### Index math

- `Pos(idx)` requires `0 <= idx < Rows*Cols`; other values produce meaningless results (documented precondition, not checked).

### `LookAhead`

- Literally `At(p.Move(d))` with the same `(value, bool)` out-of-bounds semantics.

### `CountSequence`

- Counts forward matches along all 8 directions; palindromic sequences match in both directions per pair ("aa" in "aaa" is 4, not 2).

### nil `*Grid` receivers

- Tolerated method-by-method (rule lives on the `Grid` type doc and the `At`/`Find` comments).
- Degrade to empty/false: `Find`/`FindAll`/`Count`, `Apply`/`FloodFill`/`CountRegions`/`CountSequence`, `Clone`/`Pad`/`Map`/`Symmetries`/`All`/`Corners`/`Idx`/`Pos`/`Equal`/`String`/`Cardinals`/`Surrounding`, and all fluent queries.
- Dereference and panic: `At`/`MustAt`/`Set`/`Is`/`Fill`/`Replace`, `Rows`/`Cols`/`IsInside`/`Wrap`/`LookAhead`, the `RowAt`/`ColAt` families and their `Seq` iterators, `SubGrid*` (except `SubGridInto` with a nil `dst`, which returns false), `Transposed`/`RotatedCW`/`RotatedCCW`.
- `Wrap` also panics on a zero-value or degenerate grid (Rows or Cols ≤ 0: no period to wrap against), not only on a nil receiver.

## Queries

- Contradictory filters (`WhereValue('a').WhereValue('b')`, eq overlapping not-eq) filter everything out; duplicates are idempotent.
- The 5th+ distinct `WhereNotValue` falls back to a closure chain → the only allocating filter path.
- `Cells().All()` yields `CellEntry[T]`; `Grid.All()` yields `(Point, T)`.
- nil grids and out-of-bounds inputs degrade silently (empty/false), never panic.

## `SparseGrid`

- Stores only cells that differ from fill: `Set(p, fill)` unstores.
- `Len`/`Count`/`All`/`Points`/`Bounds` see live cells only; `Count(fill)` is always 0.
- `All`/`Points` iterate in map order (never assert on order).
- `Bounds` is an O(n) scan returning the min/max live `Point`.
- `String` renders the bounding rectangle with fill gaps; `""` when empty.
- Zero value is usable (reads are safe before the first map allocation); a nil _pointer_ panics like any nil pointer.
- For sparse flood fill / region counting, compose `Points()` with `graph` (state = `Point`); don't port dense `FloodFill`.
- Hot paths (`At`, the `Set` cycle, `Has`, `Count`, `Bounds`, `Points`/`All` loops) are pinned 0-alloc in `grid/zero_alloc_test.go`.

## Collections

### `set`

- Element order in `Seq`/`Items`/`ItemsInto`/`Pop` is unspecified (map iteration) → never assert.
- Zero value usable; nil _pointer_ panics.
- Algebra: noun methods (`Union`, `Intersect`, `Difference`, `SymmetricDifference`) return fresh sets and never alias inputs; verbs (`AddAll`, `RemoveAll`, `RetainAll`) mutate the receiver.
- `Intersect`/`RetainAll` force the first argument (avoids the zero-args ambiguity).
- Zero `others`: `Union`/`Difference` return a copy.
- `Union` presizes to combined input size (no rehash, over-reserves on heavy overlap); `UnionGrow` grows on demand (tight memory, rehashes on disjoint input) — same elements.
- `Clear` keeps allocated capacity until the value is dropped.

### `stack`

- Views use pop order (top-to-bottom) and never consume: `Seq`, `Into`.
- `Pop` on empty returns `(zero, false)` (empty is not an error); `MustPop`/`MustPeek` panic.
- `Pop` zeroes the released slot so big stacks don't pin references.
- Zero value usable; nil _pointer_ panics; `Clear` keeps capacity.

### `queue`

- `Queue`/`Deque` mirror the Stack vocabulary: `Push` to back, `Pop`/`Peek` at front.
- Deque owns the mechanism (slice + moving front index, headroom-preserving recenter, compaction when the head wastes half of ≥32 slots); `Queue` is a thin FIFO-only wrapper → never give `Queue` both-end methods.
- Views are front-to-back and non-consuming.
- `PopFront`/`PopBack` zero released slots; compaction zeroes the vacated tail so popped items stay GC-reachable (pinned by `TestDequePopFrontReleasesItems`).
- `PushFront(a, b)` keeps argument order at the insertion point → the first argument ends up at the very front.
- `Clear` keeps capacity.

### `auheap`

- No usable zero value: a comparator is required → `NewMin`/`NewMax`/`MakeMin`/`MakeMax`.
- Comparators follow the `slices.SortFunc` convention (negative = a first), so `cmp.Compare` plugs in directly.
- Sift mechanics come from `container/heap` behind an unexported adapter; the public API stays typed.
- Allocation is escape-dependent, not a fixed cost: the package benchmarks measure `Push` and push+`Pop` at 0 allocs, but `Drain` at ~1 alloc per element (and a fill-then-drain of an escaped heap shows ~1 alloc per push _and_ per pop, from `container/heap`'s `any` boundary). Deliberate cost of stdlib reuse, don't vendor sift code.
- `Drain` consumes by design; there is no non-consuming pop-order `Seq` (a heap can't be read in order without popping).
- `Clear` keeps capacity.

### `freq`

- `Max`/`Min` resolve ties arbitrarily (map order) → never assert which tied value wins.
- Entries with a count ≤ 0 are ignored.
- The no-skip path is 0-alloc (no skip set is built).

### `group`

- Empty buckets never remain: `Remove`/`RemoveSet` delete the key once its bucket empties → `len(m)`/`range m` see live keys only.
- Missing keys/values are silent no-ops returning false.
- `Remove` deletes only the first matching occurrence and preserves bucket capacity (steady-state `Add`/`Remove` is 0-alloc).
- `Add`/`AddSet` panic on nil maps (plain map assignment); lookups report false on nil.
- `Collect` keeps duplicate values in yield order; `BySet` drops them.
- Build paths (`Collect`, `BySet`, first-time `AddSet`, slice growth in `Add`) allocate by design.
- Benchmarks pin both bucket shapes: shared buckets run exactly at the hand-written plain-loop floor (the seq plumbing adds nothing); unique-key shapes (e.g. grouping by slice index) run ~1 alloc per bucket (`Collect`) and ~3 per bucket (`BySet`) — the cost of constructing the bucket, not loop overhead.

### `bitset`

- **Value type**: mutating methods return the updated Set → assign it back (`s = s.Add(3)`) or the change vanishes. Never switch to pointer receivers.
- Positions outside [0, 63] panic (out-of-range is a programmer error, never ignored).
- Zero value is the empty set; the type stays comparable/hashable at any contents (that's the point vs `set.Set`).
- `Remove` ignores valid-but-absent positions.
- `Range(lo, hi)` is inclusive; reversed or out-of-range bounds panic.
- `Positions`/`String` allocate by design; all other operations are 0-alloc (pinned by `TestZeroAllocations` in `zero_alloc_test.go`).
- `ShiftLeft`/`ShiftRight` are the only lossy operations (edges drop; counts in [0,63] enforced by panic); `Rotate` wraps modulo 64 and never loses.
- The raw word is reachable via `Bits()`/`FromBits()` (puzzle inputs that are literal bitmasks); these two ops are uncovered by tests.
- `Union` on the word type is ~3.6ns vs ~700ns for the equivalent `set.Set` union — the pairing stays visible in `bitset_bench_test.go`.
- Keep it a **struct wrapping `uint64`**, never `type Set uint64` (a defined type inherits arithmetic: `a+b` equals union only when disjoint, `a-b` isn't Difference, raw `<<` bypasses guards); a true alias would forbid methods.
- A dynamic multi-word bitset is deliberately deferred; don't add it speculatively.
- `Clear` returns the zero Set (value type; nothing to retain or release).

### `interval`

- Always **canonical form**: sorted by Lo, never empty, pairwise disjoint AND non-adjacent ([1,3]+[4,6] → [1,6]). Every mutating/algebra method must preserve it (`Equal` is a plain compare; binary searches rely on it).
- `Integer` constraint (ints only) makes adjacency (+1) well-defined; wrap-safe at the type maximum via `adjacent`/`reaches`.
- The zero `Span` is the point [0,0], never a missing value; "no overlap" is always a separate bool.
- `Len` computes in uint64 space (signed negatives count correctly), returns 0 for empty spans; a span covering the whole uint64 domain wraps to 0 (documented).
- `Cut` with an empty `by` removes nothing and yields the single piece `s`.
- Algebra mirrors `set`: nouns return fresh values, verbs mutate.
- `Union` is a linear two-pointer merge; `SymmetricDifference` = Differences + Union; `Intersect` inline-merges the one adjacency case.
- The obvious `Union` alternative (concat both span lists, sort+merge through `New`) measured ~17× slower on interleaved 10k-span inputs (~236µs vs ~4.1ms, medians of 5 runs; one-off scratch benchmark, 2026-12-13, uncommitted — re-measure before reverting).
- Query paths (`Contains`, `ContainsSpan`, `OverlapsSpan`, `Overlaps`, `Equal`, `IsSubset`, `Len`, `Min`/`Max`) are pinned 0-alloc by `TestZeroAllocations` in `zero_alloc_test.go`.
- Benchmarks (~10k spans): Union 232µs, Intersect 146µs, Difference 257µs, Contains ~120ns/lookup.
- `Clear` keeps capacity.

## Math (`aumath`)

- Digit helpers count places 1-based (`Digit` from the left as written, `DigitFromRight` from the units digit); `(0, false)` past the number's length; panic on base < 2 / place < 1.
- Negatives use `Abs`, so the most negative value of a type has undefined digits.
- `Abs`: fixed-width caveats — int minimum overflows unchanged; `Abs(-0.0)` stays `-0.0`.
- `ModPow`: panics on mod ≤ 0 or exp < 0; uses int64 intermediates so int8–int64 are exact when mod² fits int64 (mod ≤ 3037000499); silently wraps beyond that.
- `GCD`/`LCM` are non-negative and take `(a, b, rest...)`; `LCM` wraps silently on overflow.

## Input & parsing

### Constructors

- `FromStrings`, `FromRunes`, `FromRawStrings` tolerate a single trailing `\r` per line; `FromBytes` handles CRLF and trailing blank lines itself.

### `parse`

- Panics by design (malformed puzzle input is a programmer error): `Must`, `MustAtoi`, `MustByteToDigit`; `Lines` panics on unreadable files.
- `Lines` strips one trailing `\r` per line and the single trailing newline at EOF; preserves interior blanks; returns nil for an empty file.
- `Ints` never fails (nil when no integers); binds `-`/`+` to a number only when the previous byte isn't a digit → `"2-4,6-8"` → `[2 4 6 8]` but `"x=-5"` keeps `-5`. Don't "fix" this heuristic (range puzzles).
- `IntFields`/`SplitInts` are strict and panic per malformed field; `SplitInts` trims parts, and empty input is one empty part → panics.
- Regex helpers compile per call (fine at puzzle scale; hot loops precompile).
- `FindGroups` → `(nil, false)` for multi-shape lines; `Groups` panics on no match; `GroupsAll` → nil on zero matches.

## Search & traversal

### `graph`

- The goal predicate is checked when a state is **popped** (the only correct time for Dijkstra/A*); a nil goal runs to exhaustion.
- BFS marks visited at enqueue time and never expands a state twice.
- Dijkstra/A* skip stale frontier entries via the best-known distance; costs must be non-negative (documented precondition).
- A* is optimal only with an admissible heuristic.
- DFS fills no `Dist`; visits siblings in stack order (last-added first).
- Hot loops allocate nothing per state (one hoisted `add` closure; boxing-free internal frontier heap). Don't swap `auheap` in for the frontier (its `any` boundary costs ~1 alloc per push/pop).
- Remaining allocations are result maps/slices/frontier growth → no `AllocsPerRun` pinning; `graph_bench_test.go` documents them (~330 allocs per full 140x140 flood).

### `walk`

- Every node is processed exactly once across all roots (memoized; duplicate children are fine).
- `In` uses the binary-tree convention: children[0], node, children[1:].
- `Evaluate`: leaves get a zero-length values slice; it is postorder by definition; the values slice aliases an internal shared buffer and is valid only during the compute call → don't reintroduce per-frame value slices.
- Cycles return errors wrapping `walk.ErrCycle`, with the chain in the message ("a -> b -> c -> a").
- Recursion-based: Go stacks grow to 1GB → puzzle-scale depth is safe (unlike the iterative `graph.DFS`).
- Per-node allocations are dominated by the caller's children callback; the library adds none.

## CLI & debug

### `flags`

- Exits the process on unknown flags (`flag.ExitOnError`) → right for a CLI, wrong for tests (call `ParseArgs`).
- Parsing stops at the first positional argument (stdlib behavior) → put input paths last.

### `dbg`

- Stdin-based interactive helpers; deliberately untested; never call from tests or benchmarks.

## Testing

- Zero-allocation pins live in each package's `zero_alloc_test.go` registry; `just docs` regenerates `zero_alloc.golden.md` and `docs/allocations.md` from it. Never hand-write an allocation claim.
- `testing.AllocsPerRun` returns `mallocs / runs` as **integer** division, so "0 allocs" means fewer than one allocation per run on average, not zero total. It is also escape-dependent: the same method can be 0-alloc in one shape and allocating in another, which is why every case records its scenario.
- `internal/testutil` is test-only (not public API): `MustPanic`, `AssertZeroAllocs`, `AllocCase`. Set `AUTIL_UPDATE_DOCS=1` to rewrite the golden files (normally via `just docs`).

## Module layout

- `experiments/` is a **separate Go module** with a `replace` back to the parent → not a library package.
- It is excluded from the parent `go test`/`go vet` globs; run it via `just experiments-test` / `just experiments-bench`.
