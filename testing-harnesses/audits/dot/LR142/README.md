# LR142: Admission budget can reverse a remote merge result

**NEGATIVE_WITH_EVIDENCE for a default change.** Keep adaptive stock
grouping. Bounding each speculative union by both the piece limit and
one-eighth of the cache helps some sparse joins when stock admits a
long chain. It can increase transferred bytes when stock correctly
rejects that same chain under memory pressure. Do not extrapolate from
the 64 MiB cache alone.

| 4 ms/250 MB/s simulated link | Cache | Stock → cap GETs / bytes | Paired total / p95 |
|---|---:|---:|---:|
| Sparse chain, cold | 64 MiB | 22 → 16 / 10.80 → 7.60 MB | .70× / .93× |
| Same chain, cold | 2 MiB | 48 → 44 / .79 → 1.64 MB | 1.14× / 1.21× |
| Sparse chain, some warm pages | 64 MiB | 32 → 32 / 10.53 → 7.34 MB | .78× / .79× |
| Uneven chain, cold | 2 MiB | 24 → 15 / .39 → 1.13 MB | .99× / 1.01× |

Overlap-only cut default-cache cold-chain bytes to .79 MB, but raised
batch time 1.50× and p95 1.64×. On dense eight-worker reads it was
2.44× slower. In the constrained cold-chain panel stock admitted zero
prefetch pages and let demand dispatch itself; the cap admitted 60
pages, four fewer GETs at twice the bytes. Wider prefetch is not free
even when admitted, and pre-submitting requests can reorder urgency.

720 exact partition checks agreed with exhaustive enumeration. In the
cold no-hole model the stock-to-oracle median gap was ~16% at P=1,
3% at P=2, and 1% at P=8. That oracle does not model the admission
reversal. LR80 independently found all 321 native traced prefetch
windows contiguous at actual page granularity; this work does not
replace that stronger workload-coverage result with generated shapes.

480 controlled native cells, 15,360 exact byte comparisons. Actual
engine ranged transport path with local canned 206s and synthetic
delays; no live S3, network, or real workload frequency claim. See
[SOURCES](SOURCES.md), [reproduction](REPRODUCE.md) and raw receipts.

Race: warm-chain lab and five pinned DF22/DF23 range, restart,
corruption, eviction and torn tests pass. Older F12 cache-handle test
still expects logical slot bytes, and reports 40,960,000 physical vs its
32,784,000-byte assertion on both the parent and this lab. Record this
inherited MA202 accounting-contract mismatch as a failure, not a pass.
Exact preview patch reapplication passed; nothing in selected source changed.
