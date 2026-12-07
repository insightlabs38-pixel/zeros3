# LR273: duplicate demand is inside deep verification, not between the measured jobs

Ran exact native verification and dry-run GC on two owned sealed-pack fixtures: three real curl releases as versions of one key, and a separate overlap-positive control that combines the same authentic bytes. The diagnostic changed no proof or deletion policy. Captured **1,384 successful local pack-file extents** with coverage of observed direct methods; **0 unlocalized bytes** from their Read/WriteTo fallbacks. This traces pack-file demand only; not loose-file, kernel-readahead, media, or algorithmic savings.

| Store | Deep Verify observed demand | Unique located extent bytes | Same extents as dry-run GC | Same extents as shallow Verify |
| --- | ---: | ---: | ---: | ---: |
| Natural version history | 36,357,592 B | 13,003,321 B | 10,788 B | 10,788 B |
| Deliberate overlap control | 53,820,164 B | 13,221,969 B | 11,024 B | 11,024 B |

Inside deep Verify, natural per-chunk reachability reads and whole-object reads each asked for the exact same 12,992,533 B of extents. The overlap control reused unique extents across differently ordered manifests, even though its whole pass asked for 30,285,975 B. These are required separate proof stages. Neither the whole-object proof nor its freshness behavior may be removed based on these counts.

**Decision:** don't build a DINGO-style cross-operation scheduler on this evidence. Overlap with either shallow operation was below 0.03% of deep demand in both fixtures. The large within-deep byte overlap suggests a cache-residency question, not a reason to substitute checksums: [LR274](../LR274/PLAN.md) measures kernel-accounted reads at real proof boundaries without reordering or evicting between them.
