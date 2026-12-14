# Zero-allocation pins

Generated from each package's `zero_alloc_test.go` registry by `just docs`. Do not edit by hand.

## auheap

| Method | Pinned scenario |
| --- | --- |
| `Len` | length query |
| `IsEmpty` | emptiness query |
| `Peek` | top element without consuming |

## aumath

| Method | Pinned scenario |
| --- | --- |
| `Digit` | base-10, place 4 from the left |
| `Digit out of range` | place past the number's length |
| `DigitFromRight` | base-10, place 4 from the units digit |
| `GCD` | three arguments |
| `LCM` | three arguments |
| `ModPow` | 2^64 mod 1e9+7 in int64 intermediates |

## bitset

| Method | Pinned scenario |
| --- | --- |
| `Has` | member present |
| `Len` | popcount |
| `IsEmpty` | non-empty set |
| `Union` | two sets |
| `Intersect` | two sets |
| `Difference` | two sets |
| `SymmetricDifference` | two sets |
| `Equal` | two sets |
| `IsSubset` | two sets |
| `IsSuperset` | two sets |
| `Overlaps` | two sets |
| `Disjoint` | two sets |
| `HasAll` | two present positions |
| `HasAny` | one present, one absent position |
| `IsProperSubset` | two sets |
| `IsProperSuperset` | two sets |
| `Bits` | raw word |
| `FromBits` | raw word literal |
| `ShiftLeft` | by 3 |
| `ShiftRight` | by 3 |
| `Rotate` | by 3 |
| `Min` | lowest present position |
| `Max` | highest present position |
| `Add` | two new positions |
| `Remove` | one present position |
| `Seq` | iterate positions |

## freq

| Method | Pinned scenario |
| --- | --- |
| `Max no skip` | pick the most frequent value |
| `Min no skip` | pick the least frequent value |

## grid

| Method | Pinned scenario |
| --- | --- |
| `At` | in-bounds read on a 50x50 byte grid |
| `LookAhead` | peek one step from an in-bounds point |
| `Set` | overwrite one in-bounds cell |
| `RowInto` | row into a caller buffer with capacity |
| `ColInto` | column into a caller buffer with capacity |
| `SubGridInto` | 10x10 subgrid into a pre-sized destination |
| `RowSeq` | iterate one row |
| `ColSeq` | iterate one column |
| `SubGridSeq` | iterate a 10x10 subgrid |
| `BorderSeq` | iterate the border |
| `All` | iterate every cell as (Point, T) |
| `Cells.All unfiltered` | fluent query with no filters |
| `Cells chained WhereValue + Where` | one typed filter plus one custom predicate |
| `Neighbors.All with chained Where` | cardinals, WhereValue plus a custom Where |
| `Neighbors chained WhereNotValue x3` | three typed exclusions (within the 4-slot array) |
| `Ray.All` | 10-step ray with Take |
| `Find` | search the whole grid for one value |
| `Count` | count one value over the grid |
| `Idx` | point to flat index |
| `Pos` | flat index to point |
| `Apply` | map every cell with an identity function |
| `CountSequence` | three-byte sequence across all 8 directions |
| `Line` | Bresenham between opposite corners |
| `Cardinals` | 4-side struct accessor around the center |
| `Surrounding` | 8-way struct accessor around the center |
| `Corners` | four corner points |
| `CardinalDirs` | direction-set copy |
| `DiagonalDirs` | direction-set copy |
| `AllDirs` | direction-set copy |
| `Sparse At` | map read of a live cell |
| `Sparse At unset` | map read of an unset cell (returns fill) |
| `Sparse Has` | membership check |
| `Sparse Set live` | overwrite a live cell |
| `Sparse Set fill unstore` | set fill (unstors) then restore |
| `Sparse Unset and Len` | unset a missing cell plus Len |
| `Sparse Count` | count one value over live cells |
| `Sparse Bounds` | min/max scan over live cells |
| `Sparse Points loop` | iterate Points |
| `Sparse All loop` | iterate All |

## group

| Method | Pinned scenario |
| --- | --- |
| `Has` | present value |
| `Add` | into a bucket with spare capacity |
| `Remove` | present value |
| `Add and Remove` | steady-state pair on one bucket |
| `Remove missing key` | silent no-op |
| `HasSet` | present value in a set bucket |
| `RemoveSet and AddSet` | steady-state pair on one set bucket |
| `RemoveSet missing key` | silent no-op |

## interval

| Method | Pinned scenario |
| --- | --- |
| `Contains sweep` | binary search over 0..600 step 7 |
| `OverlapsSpan` | one span against the ranges |
| `ContainsSpan` | one span against the ranges |
| `Overlaps` | two range sets |
| `IsSubset` | two range sets |
| `Equal` | two range sets |
| `Len` | counted without enumerating |
| `Min` | lowest covered value |
| `Max` | highest covered value |
| `IsEmpty` | non-empty ranges |

## parse

| Method | Pinned scenario |
| --- | --- |
| `Must` | non-error value pass-through |
| `MustAtoi` | valid base-10 integer |
| `MustByteToDigit` | digit byte |

## queue

| Method | Pinned scenario |
| --- | --- |
| `Queue Push` | one item into a pre-sized queue |
| `Queue Push many` | four items at once |
| `Queue Pop` | push then pop |
| `Queue Peek` | push then peek |
| `Queue Len` | length query |
| `Queue IsEmpty` | emptiness query |
| `Queue Seq` | front-to-back iteration |
| `Queue Into` | into a caller buffer with capacity |
| `Deque PushBack` | one item at the back |
| `Deque PushFront` | push front then pop front |
| `Deque PopBack` | push back then pop back |
| `Deque PeekFront` | push back then peek front |
| `Deque PeekBack` | push back then peek back |
| `Deque Seq` | front-to-back iteration |
| `Deque Into` | into a caller buffer with capacity |

## set

| Method | Pinned scenario |
| --- | --- |
| `Has` | member present |
| `Has miss` | member absent |
| `Len` | element count |
| `IsEmpty` | non-empty set |
| `Add` | insert then remove |
| `Remove` | absent element |
| `Pop` | insert then pop |
| `Seq` | iterate without consuming |
| `ItemsInto` | into a caller buffer with capacity |
| `Equal` | against a one-element set |
| `IsSubset` | against a one-element set |

## stack

| Method | Pinned scenario |
| --- | --- |
| `Push` | one item into a pre-sized stack |
| `Push many` | four items at once |
| `Pop` | push then pop |
| `Peek` | push then peek |
| `Len` | length query |
| `IsEmpty` | emptiness query |
| `Seq` | pop-order iteration |
| `Into` | into a caller buffer with capacity |

