# MA10: namespace scan allocation and checkpoint hashing

**EFFECTIVE.** Reviewed 17962–19915 on the immutable Q1-tested source `133703d6d8a8d7c6c6eccf4218b88877ae15ab36`. Four disjoint patches, no format/default change. [Method and deferred alternatives](METHOD.md).

| Candidate | Measured effect on native code | Disposition |
|---|---|---|
| Reuse a table iterator and key scratch on seek | 160→0 B/op short, 352→0 B/op long, two→zero allocations. Short seeks −24.2% paired wall with all five improving; long seek and complete scan time inconclusive. | PROMISING_NEEDS_VALIDATION on actual delimiter-heavy listings; scratch may retain its largest visited key. |
| Pick a winning overlay key before copying | Complete scans with a native table, two overlays and tombstones: short −6.9%, long −24.2% paired median, five of five pair improvements in both. Seek controls inconclusive. | PROMISING_NEEDS_VALIDATION; seek/scan mix determines net win. |
| Reconstruct checked metadata keys into exact capacity | Hashed 512-row archive walk, long-key bytes/op 427,594→239,545, allocations 2,084→1,573 and paired time −18.1% (five improvements). Short keys save allocations, not time reliably. | PATCH_READY for the opt-in metadata page archive, not the default request path. |
| Fit full checkpoint SHA buffer to actual body | One row 1,048,787→1,744 B/op, paired time −97.7%; 300 rows 1,048,786→32,976 B/op, paired time −84.0%. The 16,000-row control still uses the original cap and its time overlaps no effect. | PATCH_READY; whole-file hash is still read and checked. |

Each isolated diff ran native generated-table overlay/tombstone and seek reference checks, exact 512-row metadata walks. Both archive root hashes matched across all five builds. Native persisted generations with 1, 300 and 9,000 rows each verified successfully. Reapplying each patch to a separate immutable checkout reproduced the measured source bytes. No full suite or production performance claim. A separate build stacking the four disjoint diffs passed 12 focused engine tests, including generation rollback and journal binding, signed LIST ordering and pagination, exact archived checkpoint pages, and binary page golden records. It was an interaction check, not a compounded speed or storage claim.

Benchmarks are five interleaved alternating pairs using Go 1.27.0, Linux/amd64 EPYC 9V74, four Go processors, warm local storage. Native scan uses model data and the actual generation writer; native digest timing includes local file reads but not opening a Store. Zero allocation in the iterator lane is steady state in a particular view, not a zero-allocation HTTP request. None of these gains is added to MA9's independent comparisons.

Next: recheck the highest-confidence fixes on the live revision separately. Pursue a random-range literature batch after MA9/MA10; compare storage and point-read costs of bounded byte geometry without relaxing authentication.

[Exact patches](patches/) · [Code](code/) · [Raw](raw/summary.tsv). Reproduce the isolated timings: `bash code/run.sh REPO /path/to/go FRESH_SCRATCH focus`. Reproduce the affected integration test: `bash code/integration.sh REPO /path/to/go OTHER_FRESH_SCRATCH iter merge metakey genbuf`.
