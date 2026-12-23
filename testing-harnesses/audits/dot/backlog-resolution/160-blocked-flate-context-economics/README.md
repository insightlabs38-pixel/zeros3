# 160: COVER for actual blocked warm DEFLATE packs

F15-I017. Current DF139 owner engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c, 8c8941471b643db3f833a6246fb3f0795041c396. Existing stagePackDict samples compressible larger records and uses four legacy 128-byte segments. Compare precise original trainer with the current COVER algorithm, matching the original record probe/thinning and 32 KiB hard DEFLATE window. Include no-dictionary control. Actual native pack writer with both repair dictionary copies, record and index overhead, and full verifyPackFile. Real historical Go source (128 unique 64KiB chunks across two revisions), CLDR/CRD (64), and ELF (128 across two revisions). Controlled fixed 64KiB geometry, not a claim about CDC distributions. Three rotated repeats per cell.

| Actual pack | None bytes | Legacy bytes | COVER bytes | COVER vs legacy | Median CPU legacy→COVER ms |
|---|---:|---:|---:|---:|---:|
| Source / 8K blocks | 3182775 | 2850727 | 2799228 | -1.81% | 800→629 |
| Source / 32K blocks | 2786523 | 2667515 | 2638803 | -1.08% | 223→309 |
| JSON / 8K blocks | 438724 | 410181 | 342496 | -16.50% | 103→122 |
| JSON / 32K blocks | 362213 | 384506 | 324142 | -15.70% | 55→130 |
| ELF / 8K blocks | 4380678 | 4116719 | 4080818 | -0.87% | 634→827 |
| ELF / 32K blocks | 4047231 | 3958806 | 3934405 | -0.62% | 360→348 |

COVER is consistently smaller, especially JSON. But training allocation raises total pack stage allocations to ~10.8–11.1MB from ~2.4–3MB; source/ELF benefit is limited and some timings are noisy. The expensive standard DEFLATE dictionary Reset dominates most 8K runs, which explains why no-dictionary control is so fast. JSON 32K legacy actually loses to no dict after repair-copy costs; current COVER recovers the lost space and beats no dict 10.5%. Source 8K noisy paired wall not a robust speedup claim. All measured packs decode-verified, all native rows verified and counted, no production change.

Held general default; promising context-admission for structured blocked records, independent of native small-record preset (DF35). Next: cheaper candidate admission priced on actual sampled encoded records with two-copy overhead, diverse JSON/source/ELF holdouts, and distinct native prepared-context reuse for blocked records versus Go flate.Reset. Do not apply universally based on this panel.

Reproduce Go 1.27 pinned engine, ZEROS3_LZRC131_ROOT and GOMAXPROCS=2, TestBacklogBlocked160 from code files. Exact source digests and 54 individual complete native pack receipts included.
