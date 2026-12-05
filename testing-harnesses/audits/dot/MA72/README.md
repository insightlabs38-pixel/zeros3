# MA72: splice range and construction audit

Contiguous DF39 a87a40f2 lines 101,763–103,052. Deep canonical splice table,
COPY/PAGE/child reads, construction, optimizer pricing and stage closure
were reviewed. Existing recipe and feature gates remain unchanged.

| Result | Evidence and disposition |
|---|---|
| **Clip speculative deep reads** | A 128 B Snappy boundary read went 131,072→10,003 logical body B; another 131,072→1,741 B. Both still one positioned call and exact output. Window limits follow the final touched COPY or full decoded PAGE, not output byte count; child replay stays on its own body. **PATCH_READY.** |
| **Cold table shape** | Pre-size the decoded segment array conservatively: 32,768 records in several table members allocate 12.68→2.68 MB; single member 12.51→2.51 MB. Adopt a single verified table slice without a copy and charge large declarations only incrementally. **PATCH_READY.** |
| **Other request scratch** | In a deliberately COPY-dense 64 KiB request, reuse of the COPY buffer alone changes 516→5 allocations and 196.7→131.3 KB. The output is identical. On real narrow Parquet requests, clipping the body speculation does most of the allocation reduction. **PATCH_READY, scope-specific.** |
| **Redundant construction reads** | Use the SST payload already read under its original checksum policy, and don't hash nested tar members for an empty sharing set. Exact fixture SST input falls 103,154→54,803 B and 230→156 calls; nested tar 9,564,052→6,657,196 B and 412→313 calls. One constructor copy buffer also drops actual LZ4 Parquet allocation about 5.64→4.13 MB. **PATCH_READY.** |
| **Bound/short-write checks** | Stock successfully returns from local COPY, Snappy and zstd calls despite an invalid writer reporting a silent short write. The selected variant returns the ordinary short-write error; valid writers retain exact output. Avoid overflow-prone range arithmetic without changing positive intervals. **PATCH_READY.** |
| **Negative/limited alternatives** | Clipped replay output alone cut zstd 128 B allocation 129,128→127,416 B, with mixed CPU. Moving a verified window across its right edge saves 16 KiB in one exact clipped synthetic case, zero when the window can grow ahead. Neither is in the selected patch. |

The synthetic COPY-only and five authentic source fixtures returned the exact
target hashes, with identical native representation IDs. In the deliberate
speculation failure, the requested readable interval still succeeds, and
missing required bytes still fail. Byte counts are logical ReaderAt work, not
physical disk or remote-read claims. Pricing remains a modeled cost, not a
recommendation to change optimizer weights.

The source and candidate diffs are independent of LR44's experimental wire.
The selected patch uses the conservative table capacity limits and keeps
existing CAS hashes, page synthesis lengths and whole proofs.

Selected ordinary B10: exact ranges, optimize/reopen, damage/refusal,
shared children, concurrent reads, decoded-window cache and SST ranges passed.
A 1,560-request shared-cache race lane, exact speculation/writer controls and
standalone build/vet passed. Expanded process-kill matrix is an additional run
still in progress at this checkpoint; it is not counted as a pass. The
superseded pre-selection duplicate matrix was stopped after the ordinary
tests so it would not contend with the selected run.

**Supplemental qualification now complete.** The selected composition passed
all 35 native process-kill cuts across legacy and grouped splice builds.
The suite verified exact acknowledged objects, reclaim/reopen, deep proof
and convergence after recovery. See [complete selected receipt](raw/root-selected-complete.txt).
