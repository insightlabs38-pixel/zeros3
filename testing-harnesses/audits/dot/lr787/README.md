# LR787: bounded preaggregation for bundle inventories

Read [DuckDB's August 2026 implementation analysis](https://duckdb.org/2026/08/25/how-duckdb-runs-recursive-ctes-faster#cardinality-evidence-governs-preaggregation), [Marcus et al., PVLDB 19](https://www.vldb.org/pvldb/vol19/p523-marcus.pdf), [Kuschewski et al., SIGMOD 2025](https://www.cs.cit.tum.de/fileadmin/w00cfj/dis/papers/umami.pdf) (aggregation/spill), and [Groß, ten Wolde and Boncz, CIDR 2025](https://www.vldb.org/cidrdb/papers/2025/p21-gro.pdf). They compare observed cardinality, partitioned versus global tables, and bounded early combination. The SQL speedups do not transfer directly: ZeroS3 needs exact SHA-ordered output and must count every occurrence even when it omits duplicate descriptors from the sort.

`node model.mjs` uses 100,000 rows, exact `(id,length)` matching, a 1,024-slot direct-mapped table, and optional 1-in-8 classification per 2,048-row window. The first-sample control can only classify once; the window method drops its decision and scratch contents between windows. Original Go sorting remains the correctness authority in the native study.

| Shape | Stock rows entering sort | First sample | Window sample | Always filter |
|---|---:|---:|---:|---:|
| Unique | 100,000 | 100,000 | 100,000 | 100,000 |
| Clustered | 100,000 | 512 | 2,427 | 512 |
| Spread across 8K | 100,000 | 100,000 | 100,000 | 87,618 |
| Repetition first | 100,000 | 97,960 | 97,960 | 97,960 |
| Repetition late | 100,000 | 100,000 | 50,200 | 50,008 |
| Cycling | 100,000 | 100,000 | 51,040 | 51,040 |

All mode/shape pairs have identical sorted final descriptors. A contradictory
length remains present and fails the exact reduction under each policy.
Rows retained before sort are not heap measurements; no CPU or storage gain
follows from this model. Window classification examines 12,500 samples even
on unique data and misses spread repetition. Continue with native authentic
corpora and phase-shift controls before considering any default. Compare the
much simpler prefix-comparator arm and measure peak heap as well as CPU.

