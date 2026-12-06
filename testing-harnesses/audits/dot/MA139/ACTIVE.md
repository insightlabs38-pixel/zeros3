# MA139 active: staging window payload lifetime and dispatch

In the normal parallel compaction/repack path, successfully encoded records have both original data and an independent compressed payload retained in their staged-row object. The writer only needs the logical length after encoding; preserve the returned length even for read errors because the pause callback charges it. Raw and compressed write ordering, CRC and SHA, pack identity, and budget/cancel behavior must not change.

Second candidate: keep two fixed row windows with one mailbox and clear rows when consumed, versus today's allocation and mailbox per prepared window. We test these changes independently and together. Keep same per-window workers, compressor states, per-record order and two-window bounds. All three exact test diffs and hashes in this directory are provisional; finish native measurements, proof checks and race before selecting. Base and artifact reconstruction in BASES.txt and MA137 reports.
