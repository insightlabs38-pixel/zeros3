# MA16: Byte-identical pack staging and offline compaction

**EFFECTIVE for native staging CPU and memory.** Reviewed all DF32 lines 29963–32117 at source 923d85ad260e35c603cdb0a66255267dc7682605. Six independent changes and two targeted follow-ups. No publication, checksum, old-data-read or recovery proof was removed. Exact pack bytes are checked before interpreting resource results.

| Mechanism | Measured effect |
|---|---|
| Plan batch cuts, then copy once | 24,000 candidates: 3.47 → 1.27 MB/op, 2,268 → 291 allocations and −63.4% paired wall. Owned slices and exact short-tail behavior preserved. |
| Permute unique locality ranks | 40,000 candidates with a digest-ordered tail: −28.6% paired wall, no added memory. Tiny and duplicate-digest paths keep the original sort. |
| Skip unused hex-map materialization | Native 768-object locality compaction dry run: 4.98 → 4.88 MB/op and 31,188 → 30,403 allocs. Wall inconclusive. |
| Stream the staged index into the existing writer | Selected follow-up: 20,000 entries 1.04 MB → 13.8 KB/op while finalizing the index, with unchanged 32-entry allocation (1.90 KB/op). Wall inconclusive; the initial fixed scratch regressed tiny packs. |
| Reuse two prepared record windows | 4,096 raw records: 1.37 → 1.05 MB/op and 4,894 → 4,831 allocs. Mixed compressed allocation gains are smaller; wall is noisy. |
| Retain logical size instead of duplicate raw data | At the first prepared 64-record compressed window, retained heap growth falls 10.64 → 6.44 MB after a forced GC, a 4.20 MB matched reduction across five pairs. Raw ownership and work counts are unchanged. |

These are local warm-path measurements. Per-window live heap is not process peak RSS, and an unchanged pack byte count is not a storage-size gain. Canonical index and CRC matches around the stripe boundaries; native reopened pack validation and identical serial/parallel outputs on raw and mixed-DEFLATE records. [Details](METHOD.md) · [Reproduce](REPRODUCE.md) · [Matched deltas](raw/complete-summary.tsv) · [Qualification](raw/qualification.txt).
