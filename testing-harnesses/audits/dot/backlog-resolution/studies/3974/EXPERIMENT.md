# Graph-parent local index versus adjacency and exact global fallback
Successor to independently fresh-replayed3972 actual official SQLAlchemy source release and SQLite history geometry. Uses same vendor-checked archive bytes and per-file verified stock CDC, same chronological and deliberately reordered authentic-content schedules. For chronological controls parent=i−1; controlled SQLAlchemy parents are none,[0],[1],[2],[3],[3],[4],[6],[6],[7,8] in the 10-item reordered schedule; SQLite parents none,[0],[1],[1],[2,3],[0]. These are modeled parent/merge relations, not a claim that official upstream commit graphs have these edges. Per root, dedup via exact union of declared parent named chunks; separately count prior globally present chunks that need fallback. No decrement/GC change or authorization based on approximate lineage.

| Sequence | Global exact logical | Adjacent-only logical | Parent-only logical | Exact global fallback gap | Peak parent index entries | Peak preceding global entries |
|---|---:|---:|---:|---:|---:|---:|
| SQLAlchemy chronological | 54,109,059 | 54,157,328 | 54,157,328 | 48,269 | 300 | 1,314 |
| SQLAlchemy controlled DAG | 54,109,059 | 61,292,535 | 57,092,312 | 2,983,253 | 388 | 1,314 |
| SQLite chronological | 6,877,680 | 6,877,680 | 6,877,680 | 0 | 43 | 57 |
| SQLite controlled DAG | 6,877,680 | 10,221,638 | 6,877,680 | 0 | 48 | 97 |

The explicit parent model removes 4,200,223 B of the SQLAlchemy reappearance penalty and all 3,343,958 B for SQLite, with exact global fallback remaining essential for SQLAlchemy. At these sizes the largest parent index is substantially smaller than the preceding global unique entry count (entry count, not measured bytes). Actual version data and exact CDC; hypothetical placement/search economics only, not physical pack allocations, native restore speed or proof of supplied graph correctness. Next design: use immutable, authenticated root parent selection only as candidate nomination/near-cache; retain exact global digest checks and fallback, full closure and version semantics independent. This ties modern CBF historical preference to true DAG boundaries rather than physical allocation order.
