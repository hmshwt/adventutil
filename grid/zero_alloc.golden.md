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

