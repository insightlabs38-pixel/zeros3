# MA71: exact DEFLATE translation

DF39 a87a40f2, reviewed contiguous lines 100,149–101,762. The existing
kind-18 recipe, proof, bounded read work, persistent format, and live branches
are unchanged. This folder contains independently reusable scratch diffs.

| Result | Evidence and disposition |
|---|---|
| **Verified ordered member lookup** | At 3,072 valid raw frames, a warm 128-byte read allocated 197,408→640 B, with 281 body B and three calls unchanged; 4 KiB 208,096→11,328 B. The ordered mode keeps no additional map. A guarded SHA-map fallback preserves legacy arbitrary ordering and falls back to caching only the parsed plan at the old tight budget. The unguarded map loses the plan in that explicit counterexample. **PATCH_READY.** |
| **Validated frame search** | Select overlap using already-verified monotone frame ends/starts, while manual unvalidated plans still do the old full checks. Isolated seven-byte late lookup at 3,072 frames 10.36→0.265 µs, and the ordered native 128-byte lane was about 178→2.0 µs combined. This is intentionally dense geometry, not universal archive performance. **PATCH_READY.** |
| **Replay exactness and smaller scratch** | OR only genuinely shared frame boundary bytes, use contiguous copy beyond them, and reuse source crossing scratch within requests. The combined holdout whole lane spent about 4.22 versus 4.33 MB heap with unchanged source reads. Whole-read latency did not improve consistently. Per-read Huffman decoder sharing allocated slightly more on the tested diverse-table histories; omit it. **PROMISING / NEGATIVE as scoped.** |
| **Compiler ablations** | Paired dense/sparse compilation reuses matching but does not change packet choice. Exact, relative, distance-corrected and gofmt recipes/outputs stayed identical. The composed detached compiler measured about 24.5 vs 24.1 MB and no reliable whole-compile gain, so do not promote pairing on throughput grounds. Compact transient positions cut roughly 1.1–1.6 MB in checked compile cells but require mechanical internal test migration. |
| **Detached decision-cell keys** | Bounded stack encoding preserves the exact digest and directory price. At actual 1,024-token cell size the dedicated variant removed 14,848 B and four allocations in the random-token microbench, with comparable local CPU. Larger inputs use the old path. Independent prototype; it is not a measured cohort-level improvement. |

Six native fixture cases proved whole and cropped bytes through six unchanged
recipe/output identities, with 64 translated frames in each nonraw case
including the gofmt holdout. Three detached versions also kept exact root IDs
and logical records. Race: 1,920 native reads sharing the plan cache, old
ordering fallback, cancellation/short delivery and exact frame proof. Six
ordinary upstream controls passed, including signed scope, authority reopen and
corruption refusal. Standalone build/vet passed. No full root suite
or pinned DF8 external-corpus lanes were run.

See [reproduction](REPRODUCE.md) and raw receipts; qualified.patch preserves
the tested composition, not an assertion that every component should ship.
