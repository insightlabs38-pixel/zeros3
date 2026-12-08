# MA652: trim repeated map scans when *all* cache entries are tracked

**Promising native microbenchmark, clean qualification pending.** Distinct from MA650's inherited-file fallback. A warmed cache already tracked all entries and touched the earliest 16 objects again before one native near-capacity write. The original loop chose one LRU victim by scanning all tracked files each time. Candidate retains early linear selection and pays a single sorted list only after eight tracked removals and with at least 256 entries left. No new long-lived state.

| Objects | Victims | Map visits stock → candidate | Stock/A/A elapsed | Candidate |
|---:|---:|---:|---:|---:|
| 128 | 13 | 1,599 → 1,599 | 0.14–0.21 ms | 0.15–0.16 ms |
| 1,024 | 103 | 100,322 → 9,189 | 1.85–6.68 ms | 1.07–1.44 ms |
| 4,096 | 410 | 1,595,925 → 36,837 | 22.1–23.3 ms | 4.31–6.19 ms |

54 exact warm ext4 fixture runs, two pins, same-binary A/A. The recently touched early objects survive, the old range drops in the same order, and all checked data agree. The clean [candidate](ma652-tracked-bulk-candidate.patch) removes instrumentation and applies over regenerated MA650, not stock DF55. It still needs a high-count **single-victim** control, mixed tracked/untracked on the same call and a clean race/producer/build qualification. It is not part of the selected overlay.
