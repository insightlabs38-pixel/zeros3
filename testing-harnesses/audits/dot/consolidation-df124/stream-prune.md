# Streamed prune frames and memo digest reuse

The writer now serializes one generated prune frame at a time and applies its validated typed form. Journal readers and replay still decode the same wire representation; invalid UTF-8 normalization goes through the ordinary decoder. When an invalid second frame is encountered, the valid first frame remains durable, with the same error and recovery behavior as before. The writer iterates the already planned digest fields for memo forgetting and cold-offload signaling instead of copying them. A nil memo never suppresses cold-root signaling.

On the current owner, isolated matching ext4 clones pruned 256 sparse or 5,632 dense versions, producing 52 and 7 durable frames respectively. Across nine rotated stock/stream/stream-plus-reuse rounds, full sparse operation median allocation fell 1.147→0.990 MB and dense fell 8.124→6.620 MB. Dense elapsed median was 20.15→13.74 ms; sparse wall time varied substantially, so the reliable sparse result is lower allocation. Exact physical journal bytes, reopened views, and the 24-case frame encoding and validation oracle matched.

- [Reproduction and evidence](stream-prune-reproduction/README.md)

12 focused tests passed in each normal and race lane with no skips, including both current cold-offload and historical interrupted/malformed-frame paths. Both Linux builds, all 55 anchors, and independent byte-exact replay of 21 native commits passed. Combined gate results in the current checkpoint refer to the preceding engine.
