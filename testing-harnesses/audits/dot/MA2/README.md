# MA2: batch pack-index validation without changing the format

**Verdict: EFFECTIVE on the native index-loading path.** Whole reopen improvement is not established.
Tested at `133703d6d8a8d7c6c6eccf4218b88877ae15ab36`, the exact Q1 qualified source.
Read lines 2188–4178 in full: ingest, pipelined hashing, pack format and proofs, parity, and initial locator construction.

## What changed

`scanPackLayout` checks the CRC over a contiguous buffered slab instead of crossing the CRC update boundary for every 52-byte row.
It parses directly from that slab without the one per-pack row-buffer allocation. It still validates layout, field limits, visit order,
and checksums, and calls the same duplicate detectors. It preserves first-failure order even if a bad row precedes a short read.

| Benchmark (warm) | Incumbent median | Slab median | Median paired change |
|---|---:|---:|---:|
| In-memory scanner, 1,024 rows | 27.49 µs | 14.54 µs | −45.5% |
| In-memory scanner, 81,920 rows | 2.188 ms | 1.238 ms | −42.5% |
| Native index worker, 1,024 rows | 44.39 µs | 30.63 µs | −30.2% |
| Native index worker, 81,920 rows | 4.085 ms | 3.241 ms | −23.1% |
| Full reopen and close, 32,768 rows | 5.747 ms | 5.699 ms | −4.4%, inconclusive |
| Staged raw proof, 4,096 × 4 KiB | 4.016 ms | 4.056 ms | +4.0%, inconclusive |

Seven interleaved replicates per lane. Peek-only removed part of the overhead on large scans, but slab CRC was faster again.
Native worker saved 64 B and one allocation per pack; tiny one-row worker latency did not reliably improve.
No storage bytes change. No cold-media or million-row persisted-locator claim; some opens skip this scanner through persisted metadata.

## Handoff

Apply [slab patch](patches/ma2-slab.patch) only to a detached source worktree. The [peek-only patch](patches/ma2-peek.patch)
is an ablation, not a second patch to stack. See [method](METHOD.md), [reproduction](REPRODUCE.md),
[paired results](raw/ab-summary.tsv), and [qualification](raw/qualification.txt).
Recheck against the live engine, regenerate its source map, and benchmark representative cached/uncached opens before integration.
LR2 should test whether physical pack-index geometry can be compressed with bounded exact ordinal access, separately from DF21 locator work.
