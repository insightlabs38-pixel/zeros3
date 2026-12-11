# LR548 | Stock repack on already-deflated source history

Package LR546's pinned source revisions into deterministic valid ZIPs with per-member DEFLATE. Each member restores its exact source input. Compare normal repack, one raw rewrite and all raw rewrites on identical copies of two retention regimes. Native reachability and full pack verification pass; all six signed whole ZIPs are identical to the latest input. No pack holes or new format.

| Retention | 4 KiB eligible mixed-pack geometry | Actual stock allocated bytes reclaimed | Actual stock replacement writes |
|---|---:|---:|---:|
| Current only | 3,051,520 | 3,088,384 | 299,589 |
| Keep one prior | 1,576,960 | 1,597,440 | 191,361 |

Unbounded raw wrote 300,746 and 193,639 B respectively for nearly the same actual reclaim. In the text control (LR547) stock repack won through compression; in this deflated archive control it wins by carrying very little live data in the packs it selects. Even if the discard format had no metadata/verification cost, its possible saved writes here are about 0.19–0.30 MB. Do not add a sparse authenticated layout for these workloads. Revisit only with a credible mixed-liveness already-compressed corpus that preserves enough live bytes in every affected source to make the normal carry expensive.
