# MA141: remove duplicate candidate arrays from pack planning

**EFFECTIVE in the isolated native planner; select the refined ownership patch.** Base MA140 SHA-256 `b6ece14806f4285509554761d3cff3afc4bf99eea1cd47c735f3fc01c7440d9e` on closed DF44. Selected combined source SHA-256 `37215057f621d7331aff03b48d7a0ec342e46033e7670db0d2575c671f8dd4a2`.

Three changes are independent: use clipped contiguous views until the whole pack plan is consumed; size the partial-carry list exactly and borrow only when every row needs carrying; keep homogeneous cold groups unchanged and stably split mixed groups in one allocation. Keep candidate order, pack/tail boundaries, tier choices and all copy/replacement/source verification.

| Isolated metadata assay | Existing allocated bytes/op | New |
|---|---:|---:|
| Native planner, 4,096 records | 598,016 | 144 |
| Native planner, 262,144 records | 40,787,750 | 7,504 |
| Native cold partition, 131,072 records, homogeneous | 32,440,272 | 0 |
| Native cold partition, same count, 50% manifests | 32,145,312 | 6,291,456 |
| Extracted carry filter, 262,144 records, 5% needed | 2,752,464 | 630,784 |

**Retention matters.** Full borrowed plan retained 12.59 MB after GC versus 19.51 MB for independent copies. A deliberately isolated first batch instead retained 12.58 MB versus 65.5 KB. The three audited callers consume whole plans and never retain a batch separately. Likewise the earlier 75%-dense carry rule increased retained heap from 10.53 to 12.58 MB at that boundary; the refined exact-size subset keeps 9.44 MB there. Preserve the earlier variant as a negative ownership control, not a default.

12,000 shaped variant-property cases plus the native planner comparisons exercised every boundary type and exact field ordering. The focused native suites passed repack/rebalance crash/pins, corrupt-source fallback and copy proof checks. Actual adaptive online maintenance wrote the same 7,568,144 bytes, 356 records and identical pack ID, with concurrent signed operations and deep reopening. No end-to-end latency or storage saving claim: these are short-lived metadata savings, and the single end-to-end run is an exactness proof rather than throughput evidence.

The source change is confined to synchronous planning and grouping. No production format, feature flag, on-disk bytes or new dependency changed. Reproduction, alias obligations, alternate patches and race/build receipts are preserved.
