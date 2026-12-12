# MA1910: Exact tombstone cursor beats repeated binary search in dense reuse

DF79 native catalog and tombstone files; all row bytes, ordered retired
and reactivated IDs, and individual live digest lookups remained exact.
Compare per-row binary search, a monotone cursor over validated ordered
IDs, and a bounded transient dense bitmap. Counts and times include the
whole tested reuse loop, not a rebuild from object bodies.

| Retired layout | Catalog rows / prior retired | CPU ms: search / cursor / bitmap |
|---|---:|---:|
| None | 32,768 / 0 | 3.89 / 3.48 / 4.17 |
| Sparse | 131,072 / 1,024 | 18.46 / 17.78 / 18.28 |
| Dense striped | 131,072 / 65,536 | 20.37 / 16.02 / 15.19 |
| Dense clustered | 131,072 / 65,536 | 15.26 / 14.19 / 15.02 |

Four rotated repeats. In striped data the bitset used 16 KiB more than
the cursor for less than 1 ms incremental median CPU; on clustered
retirements the cursor won instead. Retest the simple cursor with a
batched catalog loop; no bitmap persistence or default selected.
This revisits MA55's earlier negative cursor measurement on new DF79
fixtures and does not overwrite the old conclusion. [LR615](../LR615/)
accounts for wire-size limits and relevant modern research.
