# LR475: key-ranked locality and pack-space lifetime

Two paired clones per case; 1,200 visible keys and two historical versions per key. Native initial repack, actual durable pruning of 2,400 historical rows per copy, garbage collection, then a normal second repack attempt. All 16 measured reopened states passed deep verification and checked 19,200 exact current object reads and 16,000 exact LIST timestamps. Pack file physical bytes are Linux stat block counts, not size estimates.

| Cohort | Allocated pack bytes, all versions → pruned (both layouts) | 1,000-key read calls, ordinary → ranked | Second repack |
|---|---:|---:|---|
| Plain metadata | 4,767,744 → 1,613,824 | 1,000→14, before and after | 371 records copied in every pruned arm |
| Rich repeated metadata | 4,808,704 → 1,904,640 | 1,000→13, before and after | no eligible rewrite after GC; zero copied |

File bytes requested on each measured LIST were identical between ordinary and ranked copies. No new storage savings attributed to layout: the space reduction is pruning and GC. Initial plain arms completed; the original rich assertion incorrectly required a writer after GC, so the saved rich-only follow-up accepts the legitimate no-op and checks it explicitly. The first log and corresponding source are preserved. Timing is exploratory; a scoped signed-reader prototype and scale/cost guard remain necessary before recommending a production layout.
