# Measured actual source-file input benefit without unsafe lineage reuse
Across 49 genuine file-plan visits and 53 visible rows from actual Spark Parquet/ORC rewrites plus actual Java direct V3, upgrade and branch histories, all row IDs and independently verified physical lineage outputs are exact in all four arms. A deliberately incorrect interpreted-row cache keyed by physical digest alone returns 19/53 wrong row tuples (same physical source may have different inherited row ID/data sequence). Restrict shared caching to decoded physical projected values; apply source snapshot/manifest inheritance for each visit, physical reserved columns win.

| Cache capacity (distinct physical digests) | Actual raw logical file bytes read | Actual decoder calls | Source bytes represented at peak |
|---:|---:|---:|---:|
| 0 | 19,062 | 49 | 0 |
| 2 | 10,517 | 26 | 1,549 |
| 4 | 4,637 | 11 | 2,333 |
| 32 | 3,461 | 8 | 3,461 |

Known immutable fixture digest receipts were verified during prior acquisition and independently rechecked on cache miss; source data files are not mutable or externally resolvable. This is actual file input and real PyArrow decoder invocation count, not native disk I/O, heap residency or wall throughput. Peak last column is the original byte size represented by cached decoded scalar tuples, not their retained memory. Native cache policy requires a separate verified reader/physical identity contract and held-out larger data before performance claims. No native defaults or acceptance.
