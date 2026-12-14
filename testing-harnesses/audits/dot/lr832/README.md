# LR832 · Exact factorization of repeated root memberships

[IDEA, FAST 2024](https://www.usenix.org/system/files/fast24-levi.pdf)
factorizes indexed terms through unique chunks. Adapt only that
indirection: a verified manifest's existing query-hit set can be
scored once, weighted by distinct roots owning that first hit
set. No background inverted index or trust in mutable metadata.

[ClickHouse, 2026](https://clickhouse.com/blog/clickhouse-full-text-search-object-storage)
shows why sparse and dense postings benefit from different
representations; its observed thresholds are not ZeroS3's.
[Berens and Teubner, PVLDB](https://doi.org/10.14778/3785297.3785315)
use compact cooperative candidates for selective multidimensional
range lookups. That does not remove ZeroS3's need to validate
manifest data independently, and is not transplanted here.

`python3 factor.py >result.json` tests 120 deterministic scenarios
against exact per-root sets, with repeated identities deliberately
associated with different vectors. A colliding later identity
contributes only hits missing from its first list and prior
additions. Median loop-count ratio versus flat pair generation:

| Query width | Snapshot-like repetitions | Scored/flat memberships |
| ---: | ---: | ---: |
| 1 | 1 | 0.860 |
| 3 | 2 | 0.484 |
| 64 | 1 | 0.888 |
| 64 | 8 | 0.130 |
| 256 | 24 | 0.044 |

The denominator counts all pair emissions including injected
duplicates; the numerator excludes alias-resolution probes,
manifest I/O, root-identity hashing and weight bookkeeping.
These are algorithmic counts, not time or allocation. The
one-repetition rows do not justify extra per-manifest arrays.
