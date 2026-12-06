# LR100: Separate physical LIST metadata locality from queue width

Baseline is MA162's single request-scoped handle. Native 1,000-result pages
span one, four, and 31–32 sealed packs, plus 1,000 loose manifests and a
fully hot served-cache control. Compare four lexical handles, read-side
sorting by pack/offset then restoring wire order, and 2/4 lexical workers.
The adaptive preview samples 32 rows only on pages with at least 64 object
entries; it groups likely-cold packed pages with frequent pack transitions.

| Native evidence | Baseline → result |
|---|---:|
| 4 interleaved packs, per-page opens | 747 → 4 (four handles or grouping) |
| 32 interleaved packs, per-page opens | 979 → 32 (grouping), →893 (four handles) |
| 32 interleaved, one P2/P4 page, grouping time | 0.721× / 0.709× |
| 32 interleaved, 12 concurrent pages P4, opens | 11,748 → 384 (grouping) |
| Same burst with counter off, elapsed | 0.731× grouped; 0.626× adaptive; 1.051× four workers |
| Same burst, median paired slowest request | 0.750× grouped; 0.649× adaptive; 1.018× four workers |

Logical key order, timestamps, cursor bytes, request cache admission and verified
storage path are unchanged. The one-handle baseline already used just 31
opens for a monotonic 31-pack page and zero on hot/loose controls. Sorting
those pages is unnecessary; on hot P2 single-page requests unconditionally
sorting cost 1.214×. Four workers were often faster for one page, but did not
reliably help burst throughput or the slowest request. Burst timings are
medians of paired rep ratios; the slowest result is not a production p95.

**Keep the adaptive preview, no default yet.** Physical hints never grant
authority and every lookup re-resolves and authenticates. The full preview
can still perform extra reads after one result is already destined to fail.
MA163 should compare bounded windows and early error behavior before selection.
