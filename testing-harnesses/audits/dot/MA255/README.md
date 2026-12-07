# MA255: same cache bytes do not imply stable producer keys

**Preview held back by the DF45 producer identity gate.** Writing directly after the 41-byte prefix avoids a second compressed-body allocation while preserving every envelope byte, CRC, inflate result and publish path. A separate same-FD read hint improved larger envelopes but increased allocation at 96 KiB; not selected.

175 matched lab observations, five shapes, plus independent exact-writer controls. Large entropy writes consumed 3.09→2.30 MB of cumulative allocation, and wide entropy 339→224 KB on exact candidate. Fixture sizes are generated, and wall readings vary with test order. Wrong kind, truncated and changed-CRC files remain misses and are removed. The affected optimizer and cache behavior tests passed in the normal candidate and all 15 focused race tests passed; the mandatory producer identity test failed on six tracked kinds (D/E/O/P/R/S). Thus a byte-identical frame writer can still invalidate existing cache entries via the conservative static producer closure.

Do not promote the writer or replace tracked identities silently. MA256 measures actual build-to-build reuse after the official generated digest update. The current selected engine remains MA252. Preserve the cheap envelope code for a future properly scoped cache identity split, or when a planned version invalidation already pays the cost.
