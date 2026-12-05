# LR28: Verify every Zstd decision with fewer allocations

**Qualified in native and signed scratch paths.** Closed DF38 7a97e801e273c9a56317590a25b14cfd5549bb70. Five complete primary PDFs and one publisher full text; three also verified in the visible browser. [Sources and transfer limits](SOURCES.md).

The sampled nginx profile put **92.39% of allocation objects** and **24.99% of bytes** in fresh bytes.Reader construction. Stock creates one reader to decode and compare each emitted sequence immediately. The new owned reader calls Reset before that same decoder on each record; it does not skip, postpone or weaken verification. Separately, the prefix candidate uses the exact equivalence LCE ≥4 iff the first four bytes match. It still computes full length where the selected rank needs it. Candidate order, offsets, canonical integers and other integrity checks remain unchanged. For C visited candidates the short-predicate work is now bounded by C fixed-width comparisons, rather than walking each candidate’s full common extension. The full length of the selected rank still has the original cost.

## Five pairs, isolated reader on the model-enabled path

| Native fixture | Allocations/op stock → reader | Heap bytes/op stock → reader |
|---|---:|---:|
| Lua | 116,846 → 5,705 | 31,713,960 → 26,379,200 |
| nginx | 373,255 → 28,416 | 65,374,472 → 48,822,184 |
| Zstd-source tar fragment | 256,834 → 32,650 | 57,328,480 → 46,567,648 |

The nginx allocation difference is about **48 B per eliminated reader**. Reader allocations are now bounded by modeled blocks, not sequences. The explicit/no-model nginx control was 26,877 allocations on both sides. Stock, reader, prefix and both reproduced the same original data, skeletons, checkpoints, units, unit lengths and statistics across six streams and both model settings. No storage bytes were saved or added. The elapsed controls cover broad ranges. In the separate fixed-work process timing, each process parsed Lua, nginx and the Zstd-source fragment four times each. Five paired runs gave **−8.9% CPU for reader**, **−21.8% for the prefix predicate**, and **−25.6% for the pair** (all five pairs −35.5% to −16.5%). This excludes concurrent benchmarks and does not claim service throughput. The gains are not additive.

## Model frame and FSE controls

Match-model creation is **38.29% of sampled allocated bytes** in stock nginx. Same-window reuse clears both tables and resets insertion and reach; lazy reset defers clearing until a block uses the model. With three concatenated equal-window Lua frames, temporary heap fell from **88.66 to 55.10 MB/op** (−37.8%). One frame and changing windows do not save allocations. The same executable with reuse disabled/enabled showed **3.28 MB versus 20.06 MB** above pre-parse live heap after one forced GC inside the first raw-tail write, matching ~16 MiB of held backing. No transient bytes saved on a raw-only tail. Lazy reset avoids the unused clear, but not this lifetime cost. Preserve both frame alternatives for known same-window compressed runs; do not put either in a general-purpose default. This observation is neither RSS nor the maximum heap, and forced GC is not part of timing.

FSE row initialization was a residual allocation lead. A typed sort with stock-order fallback on equal baselines took the fixed table kernel from 165 to 12 allocations (−71% paired elapsed); skipping only empty/singleton reflective calls reached 82 allocations. On the nginx **explicit/no-model** control, typed sorting took 26,877 to 12,107 allocations. Rank order and inverse transitions matched the original on predefined tables and synthetic tied rows; the native compressed output matched. Native end-to-end elapsed for this lane is too variable to claim a standalone CPU speedup.

## Qualification and disposition

Prefer the owned-reader and exact prefix patches; typed FSE is a separate reusable improvement. The qualified four-mechanism composition (including frame-lazy for testing) passed race checks for exact main/frame/FSE behavior, 48 signed native Zstd requests across two versions, the existing Zstd reach feature test, and a standalone stdlib build. Across three fixed nginx composition pairs, model-enabled allocations fell **373,256→13,647** and bytes 65,374,514→48,421,592 per op. Do not read this as default adoption of frame reuse: the preferred core composition omits both frame alternatives and has its own native replay/parity receipt. No read-admission or integrity setting was changed for the patch.

[Freeze](FREEZE.md) · [Reproduction](REPRODUCE.md) · [Raw profile](raw/profile) · [Candidate patches](patches)
