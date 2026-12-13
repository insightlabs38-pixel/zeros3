# MA2696: append exact small projection multisets directly

Standalone patch on sealed MA2682 engine `f49307ea…`. Append mismatch
positions into the caller's slice. For up to eight positions per side,
track which right entries matched with a bit mask rather than creating
a temporary map/slice. Multiplicity, order, hint widths and fallback to
the map for larger leaves are unchanged.

| Hint comparison | Stock | Candidate |
|---|---:|---:|
| Real CMake-derived leaves, 4 bytes | 0.465 ms / 4,476 allocs | 0.152 ms / 16 allocs |
| Same leaves, 32 bytes | 0.470 ms / 4,476 allocs | 0.157 ms / 16 allocs |
| Larger control, 4 bytes | 7.98 ms | 7.51 ms |
| Larger control, 32 bytes | 6.51 ms | 5.10 ms |

Five-run medians for the mismatch comparison, not total sync.
Exact position order and count for both widths, including repeated
hints, plus randomized and signed replication and separate actual
dense and older peers. Five focused and five race checks passed.
