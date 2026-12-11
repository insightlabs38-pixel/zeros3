# MA1396: release uncompressed staging inputs after encoding

Standalone patch for DF71/72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`. Keep the source slice local to each worker; a prepared row carries only the independently owned compressed output, an owned carried record, or the raw bytes that will actually be written. No codec, write ordering, hazard recovery, pack format, or serving policy changes.

- 15 focused groups passed normally and under the race detector, including native one- and two-worker byte-identical packs across compressible, mixed and incompressible stores, and the existing pipelined writer holdout.
- With four workers, the existing recovery cases for a stop inside the second staging window and before fsync passed normally and under race. Both Linux architectures built.
- Producer keys unchanged; zero-fuzz patch replay matches SHA-256 `b278aea8e04e56fe0ce95d2385c2ff07d414b32987c4ca4cb7fc4830d40150a9`.

[MA1395](../MA1395/RESULT.md) measures why this matters: up to 1.90 MB of discarded input capacity was still reachable from one completed compressed window, and 819 KB in the mixed case. This is a retention improvement, not a demonstrated reduction in total allocation, process RSS or repack time. The patch is independent of the experimental tile layout.
