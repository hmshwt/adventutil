# Agents.md

Guidance for AI agents working in this repository. This is the condensed working guide; every quirk, exception, and gotcha lives in [`CAVEATS.md`](CAVEATS.md).

## What this is

- `go.krafteer.com/adventutil` — stdlib-only Go utility library for Advent of Code (AoC) style puzzle solving.
- No CLI, no external dependencies, no CI, no Makefile. MIT licensed (see `LICENSE`).
- Fifteen packages:

- `grid/` — centerpiece: generic 2D grid + fluent queries. Parses raw AoC input (`FromBytes`), `ParseDirection` understands `^v<>UDLRNSEW`, `CountSequence` does word search, `Ray().Values()` matches words. Also `SparseGrid[T]` (`sparse.go`, map-backed infinite grid) and `LookAhead(p, d)` = `At(p.Move(d))`.
- `aumath/` — tiny generic math: `Abs`, `GCD`/`LCM`, `ModPow`, digit extraction (`Digit`/`DigitFromRight`/`Digits`, any base). `au` prefix only when the plain name collides with stdlib: `set`/`stack`/`queue`/`freq`/`parse`/`graph`/`walk`/`interval`/`bitset` are deliberately unprefixed; `bitset` because `bits` collides with `math/bits`; `auheap` because of `container/heap`.
- `set/` — generic hash set `Set[T comparable]`: membership, set algebra (value-returning + in-place), `iter.Seq` iteration.
- `bitset/` — word-sized `Set` (positions 0-63, one bit each), same vocabulary as `set.Set`; the package doc maps each method to the bitwise op it replaces (`|` union, `&` intersect, `&^` difference, `^` symmetric difference, popcount length). Value type: comparable/hashable → map key, set element, graph state field. Raw word reachable via `Bits()`/`FromBits()` (literal-bitmask puzzle inputs).
- `interval/` — integer range algebra (`Ranges[T]`, `Span[T]`): union/intersect/difference over closed spans; membership and counting never enumerate. `Overlap`/`Cut` cover the map-a-range-through-a-rule pattern.
- `stack/` — LIFO `Stack[T]`: `Push`/`Pop`/`Peek` with `(value, bool)` on empty, `Must*` variants, pop-order views.
- `queue/` — FIFO `Queue[T]` (thin wrapper) + `Deque[T]` (mechanism holder): `Push`/`Pop`/`Peek` + `PushFront`/`PushBack`/`PopFront`/`PopBack` + `Must*`, front-to-back views.
- `auheap/` — min/max priority queue `Heap[T]`; sift mechanics from stdlib `container/heap`; comparators follow the `slices.SortFunc`/`cmp.Compare` sign convention.
- `freq/` — `Count`/`CountSeq` into a plain map; `Max`/`Min` pickers with a variadic skip list.
- `group/` — multimap helpers, the collecting sibling of `freq`: `Collect`/`BySet` group an `iter.Seq2` into `map[K][]V` / `map[K]*set.Set[V]`; `Add`/`Remove`/`Has` (+ `*Set` variants) keep buckets free of empty entries.
- `flags/` — puzzle-run CLI flags for experiments-module mains: `-p1`/`-p2` pick the part, `-s` flips to sample input, `-v` verbose. `Run` runs both parts when neither part flag is given.
- `parse/` — panicking input helpers (`Must`, `MustAtoi`, `MustByteToDigit`, `Lines`), glue to the grid constructors. Extraction: `Ints`/`IntFields`/`SplitInts` for numbers, `FindGroups`/`Groups`/`GroupsAll` for regex capture groups.
- `dbg/` — interactive loop pause `LoopBreakPoint`: stdin-based, deliberately untested, never call from tests or benchmarks.
- `experiments/` — **not a library package**: separate module `go.krafteer.com/adventutil/experiments` (with a `replace` back to the parent) for scratch mains, inputs, the accumulator freeze test (`TestAccProgram`), and `codegenprobe/` (kept generic-vs-mono-vs-baked graph probe). Excluded from the parent `go test`/`go vet` globs; run via `just experiments-test` / `just experiments-bench` (`just test` folds it in).
- `graph/` — generic BFS/DFS/Dijkstra/A*: caller picks the state type and describes edges with an expand callback; the package owns the frontier, visited bookkeeping, lazy deletion, and path reconstruction.
- `walk/` — ordered memoized tree/DAG traversals (`Pre`/`Post`/`In`/`Evaluate`/`Topo`): caller describes nodes and children; the package owns recursion, process-once bookkeeping, and cycle detection. Deliberately separate from `graph` (DFS is expand-once with no order guarantee; `walk` is order-correct with values).

## `grid/` file layout

| File                | Contents                                                                                                                                                                                                   |
| ------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `grid.go`           | Core `Grid[T]`, accessors, Row/Col/SubGrid ops, `*Seq` iterators + `All()`, `Corners()`, search & bulk ops (`Find`/`FindAll`/`Count`/`Idx`/`Pos`/`Apply`/`Pad`/`FloodFill`/`CountRegions`/`CountSequence`) |
| `builder.go`        | Input constructors (`FromSlice`, `From`, `FromStrings`, `FromRunes`, `FromBytes`, `FromRawStrings`) + fluent `Builder[T]` + shared validation error helpers                                                |
| `point.go`          | `Point` methods, `Point.Add/Sub/String`, package-level `Line` (Bresenham), `ParsePoint`                                                                                                                    |
| `direction.go`      | `Direction`, canonical constants + compass/Up-Down aliases, `ParseDirection`/`FormatDirection`                                                                                                             |
| `transform.go`      | `FlipHorizontal`/`FlipVertical` (in place), `Transposed`/`RotatedCW`/`RotatedCCW` (new grids), `Symmetries()`                                                                                              |
| `format.go`         | `String()` rendering + `format*Grid` helpers                                                                                                                                                               |
| `grid_query.go`     | `g.Cells()` fluent whole-grid query + shared `applyPreds` helper                                                                                                                                           |
| `neighbor_query.go` | `g.Cell(p).Neighbors()` fluent neighbor query                                                                                                                                                              |
| `ray_query.go`      | `g.Cell(p).Ray(d)` fluent directional walk                                                                                                                                                                 |
| `sides.go`          | `Cardinals(p)` / `Surrounding(p)` one-shot struct accessors (`Side`, 4 sides / 8 positions)                                                                                                                |
| `sparse.go`         | `SparseGrid[T]`: `At`/`Set`/`Unset`/`Has`, `All`/`Points`, `Bounds`, `Count`/`Len`, `Clone`, `String`                                                                                                      |

## Design philosophy: redundant access, one mental model

Overlapping convenience methods are **intentional**, not accidental duplication:

- Direction vocabulary: `Top`/`North`/`Up` are one value.
- Grid data: `At`/`MustAt`, the `RowAt`/`RowInto`/`RowSeq` triad, `Cells()` queries vs `All()` tuples vs `Corners()`.
- Neighbors: `Cardinals(p)`/`Surrounding(p)` structs vs `Cell(p).Neighbors()` iteration.

Rules that keep it healthy:

1. **Convenience must not cost performance** — every accessor obeys the zero-allocation discipline and stays inlineable; measure with `testing.AllocsPerRun` + a benchmark first.
2. **Duplicate access shapes, never mechanisms** — reuse the flat row-major core, unsigned bounds trick, and query plumbing; don't grow parallel machinery.
3. **No new mental model** — different names/ordering/error behavior means reshape the API, don't add to it.
4. When in doubt, add the thin accessor; cut API only when it duplicates a _mechanism_, not convenience.

## Commands

```
just test / cover / bench / vet / fmt / docs   # justfile wrappers
just experiments-test / experiments-bench     # separate experiments module

go test ./...                          # logic/correctness only
go test ./... -cover                   # aumath/parse/stack/walk/bitset/group ~100%, flags ~93%, auheap/queue/graph ~97-99%, interval/set/freq ~97-99%, grid ~92%
go test ./grid -bench . -benchmem      # benchmarks + allocs (grid_bench_test.go)
go vet ./...                           # must stay clean
gofmt -l .                             # must print nothing
```

- Correctness tests and benchmarks are deliberately separate: `*_test.go` (logic/allocation invariants), `*_bench_test.go` (performance/memory).

## Architecture: how Grid works

- `Grid[T comparable]` stores cells in a **flat row-major `[]T`**; every operation computes `idx = row*cols + col`. Never introduce nested slices.
- Bounds checks use the unsigned-compare trick: `uint(p.Row) >= uint(g.rows)` (negative coords fail in one branch).
- Constraint is `comparable` (not `any`) because `Is`, `Replace`, `WhereValue`, `Map`, `CountSequence` compare values.
- `String()` type-switches on the zero value: `byte`/`rune` grids render compact rows, `int` grids space-separated, everything else via `fmt`. `Point.String()` renders `(row,col)`.

### Naming: At / Into / Seq / Must

- `XxxAt` (`RowAt`, `ColAt`) — fresh copy, allocates; `MustXxx` panics on out of bounds.
- `XxxInto` (`ColInto(c, dst)`) — reuses the caller's buffer appended at `dst[:0]`, zero allocations across repeated calls.
- `XxxSeq` (`RowSeq`, `BorderSeq`) — `iter.Seq`/`iter.Seq2`, zero allocations, early stop when `yield` returns false, silent empty yield for out-of-bounds input.
- Transforms signal mutability: verbs (`Flip*`) mutate in place; past tense (`Transposed`, `RotatedCW`, `RotatedCCW`) return new grids.
- The same vocabulary carries into `set`/`stack`: `ItemsInto`/`Into`, zero-alloc `Seq`, `Must*`, `(value, bool)`, fresh-data methods may allocate.

### Error handling styles

- Constructors: `(*Grid[T], error)` with wrapped sentinels (`ErrInvalidDimensions`, `ErrRaggedRows`, `ErrEmptyGrid`, `ErrUnmappedValue`); always match with `errors.Is`; helpers live in `builder.go`.
- Accessors: `(value, bool)`, false on out of bounds.
- Panics only for programmer errors: `Must*`, `Neighbors().From(d)` outside the active set, `Ray(d)` with the zero direction, `Ray().Take(n<0)`.
- Iterators degrade silently (empty yield, no error).

### Fluent queries

- `Cells()`, `Cell(p).Neighbors()`, `Cell(p).Ray(d)` return query structs **by value**; modifiers return modified copies.
- `WhereValue`/`WhereNotValue` use typed state (`eqVal`/`hasEq` + 4-slot `neVals`); custom `Where` uses a `[4]func` array with an `extraPred` fallback → typical queries allocate nothing.
- Filters combine algebraically: contradictions filter everything out, duplicates are idempotent; the 5th+ distinct `WhereNotValue` falls back to a closure chain (the only allocating filter path).
- Terminals: `All()`, `Collect()`, `Coords()`, `Values()`, `First()`, `Count()`. Slices are pre-sized when cardinality is known (`GridQuery` unfiltered, `NeighborQuery` to `len(dirs)`, `RayQuery` under `Take(n)`).
- nil grids and out-of-bounds inputs degrade silently. `Cells().All()` yields `CellEntry[T]`; `Grid.All()` yields `(Point, T)` (use the latter for plain iteration).

## Coordinate and direction conventions

- Row 0 is the top row, `Row` grows downward. `Top = Direction{-1, 0}`, `Right = {0, 1}`. Top/Bottom/Left/Right is canonical; `N/E/S/W` and `Up/Down` are documented aliases.
- Direction constants and `CardinalDirs()`/`DiagonalDirs()`/`AllDirs()` (array-returning copies) are ordered **clockwise from Top**; neighbors default to all 8, in-bounds only.
- `Direction` is a distinct type (`type Direction Point`), no implicit conversion. Custom slopes (`Direction{-2, 1}`) work with `Move`/`MoveN`; `TurnLeft45`/`TurnRight45` are exact-match (non-8-way passes through); `TurnLeft`/`TurnRight` are pure vector math.
- `ParseDirection(byte)` maps AoC characters (both cases); `FormatDirection` returns canonical `^>v<` for cardinals only; `ParsePoint("row,col")` reports success instead of panicking.
- `Wrap` does toroidal modulo (negatives included); `SubGrid*` accepts corners in either order (min/max normalized).

## Performance is a design requirement

- Zero-allocation claims are registry-driven: each package's `zero_alloc_test.go` lists `AllocCase`s (method + the scenario it was measured under), `TestZeroAllocations` enforces them, and `TestZeroAllocDocs` compares the generated `zero_alloc.golden.md`. `just docs` regenerates the goldens and `docs/allocations.md`.
- Never hand-write a zero-allocation claim: add a case to the registry or it will not appear in the docs. A claim without a case is a bug.
- Touching iteration, predicates, or query plumbing can silently reintroduce allocations: fix root causes, never weaken a case.
- Known acceptable allocations: `extraPred` fallback chains, `FloodFill`/`CountRegions` work buffers, and fresh-grid returns (`Clone`, `Pad`, `Symmetries`, rotations).
- Benchmarks live in `grid_bench_test.go`, use `b.Loop()` + `b.ReportAllocs()`, target a 140x140 grid. Add new measurements there, not in correctness tests.

## Testing patterns

- External test packages (`package grid_test`, `package set_test`, …) exercising only the public API.
- Stdlib `testing` only; plain `if` + `t.Fatalf`, `t.Run` subtests. Shared helpers (`MustPanic`, `AssertZeroAllocs`, `AllocCase`) live in `internal/testutil`.
- Zero-allocation pins live in each package's `zero_alloc_test.go` (registry + docs golden), never scattered through correctness tests.
- Files: `grid_test.go` (core/constructors/primitives/transforms), `query_test.go` (all query types), `point_test.go`, `sparse_test.go`, `stress_test.go` (million-cell, skipped with `-short`), plus per-package `*_test.go` files. `interval_test.go` and `bitset_test.go` use fixed-seed brute-force oracles (canonical-form invariant; `set.Set` as ground truth).
- `aumath.Abs` fixed-width caveats are pinned by test; `CountSequence` counts palindromic pairs in both directions ("aa" in "aaa" is 4).
