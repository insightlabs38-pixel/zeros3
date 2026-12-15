# MA3434: ranking win holds on actual release members
SHA-pinned curl 8.19–8.24 archives, 192 sampled common paths,
559 distinct earlier content objects and 93 new 8.24 targets.
Both earlier-base orders used the small-budget guard on 88 of 93
queries. All ranked identities and order stayed exact in ordinary
and race. With budget four, seven paired repeats per order gave:

| Base ingest order | Stock | Bounded | Allocated bytes/query |
|---|---:|---:|---:|
| Chronological | 18.72 µs | 7.82 µs | 9,204→5,007 |
| Reverse | 18.03 µs | 7.66 µs | 8,931→4,954 |

All 14 native timing and allocation pairs favored bounded ranking.
This prices shortlist work on actual release bytes, not whole
Optimize or storage footprint. Separately, 1,291 of 8,944 feature
inserts found a full 64-entry posting. That is a follow-up clue,
not a measured win for changing index insertion.
