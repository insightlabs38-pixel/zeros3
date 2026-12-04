# MA7: native dictionary sampling and segment commit

**Verdict: EFFECTIVE for dictionary training; commit timing inconclusive.** Q1 tested source `133703d6d8a8d7c6c6eccf4218b88877ae15ab36`; DF32 is still active. The entire source slice 12019–13993 is recorded in [REVIEW.md](REVIEW.md).

| Finding | What held up |
| --- | --- |
| MA7-001: copy only the surviving dictionary sample bytes | **64 native-shaped samples: 154,240 → 32,768 B/op; 16 → 1 allocations; 76% lower paired sample-construction time**, all five pairs faster. At 8 samples, allocation 12,416 → 4,096 B/op and 56% less time. At 256 samples, a stress control outside the current 64-sample caller limit, 514,688 → 32,768 B/op. Output dictionaries byte-identical to the original reference for all 240 sampled layouts; no on-disk size change. |
| MA7-002: compact the existing pending queue in place | One fewer allocation/op in all four native commit lanes, but fsync-inclusive timings were very noisy; no throughput recommendation. The queue now retains pointer capacity up to its high-water mark and clears retired slots. |
| MA7-003: reuse the write-buffer lease object | Duplicate commit lane dropped 6 → 5 allocs/op and 23–29 B/op. No repeatable timing win on unique durable writes; do not add it to the queue candidate's gains without a combined test. |
| MA7-004: compute size once per request outside the queue lock | No stable gain in native group commits. 24-record fresh commit was 11% slower by paired median with wide overlap. Preserve as negative evidence; do not adopt on a lock-contention hypothesis alone. |

The dictionary result measures the sample-materialization kernel, not data fetch, compression trials, full compaction, or store footprint. Native commit lanes use real segment batching and fsync for new chunks; the duplicate control takes the already-durable branch. Batches per operation can drift with scheduling and the times reflect this. See [raw summary](raw/summary.tsv), not the ratio of headline medians.

Go 1.27.0 linux/amd64, GOMAXPROCS=4, five alternating runs per lane. Two candidates in every pair see the same source corpus bytes. 35 focused top-level passes across baseline and four isolated variants: dictionary differential and legacy dictionary copy, joined readback, duplicate suppression, segment restart/recovery and multipart/copy. Exact patch reapplication matched the test engines. Full root suite and broad race not run. No durability check, wire format or on-disk byte accounting changed.

Run `bash code/run.sh <repo> <go-1.27.0> <empty-scratch>` to reapply each archived patch from the pinned source.
