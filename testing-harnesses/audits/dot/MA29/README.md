# MA29: representation proof and cache costs

Scope: DF33 0905867, 1,960 primary source lines. Result: one isolated lifecycle fix, five exact reusable cost reductions, and three unselected optimizations. No persistent format or default changed; the combined patch is informative, not a general packed-read recommendation.

| Mechanism | Matched evidence |
|---|---|
| Cache FIFO incarnation and bounded compaction | Stock normal replacement fails the FIFO regression. Final passes. 1/32/4,096-root churn paired time −75/−58/−29%, all five; benchmark terminal capacity 17/319/8,704 vs hundreds of thousands of slots. |
| Size verified index scan to actual rows | 1 row 65,640 → 144 B; 24 rows 65,640 → 1,120 B. Isolated paired time −96% and −81%, five of five. Larger scans kept the same ~64 KiB ceiling. |
| Pre-size sorted catalog owner output | 4 × 4 owners 1,936 → 864 B and −52% paired time; 16 × 64 owners 69,616 → 34,304 B. Applies to ingestion/planning diagnostics, not every GET. |
| Canonical root descriptor decoding and sized file reads | Five byte-exact roots. At 512/5,000 descriptors, cold parsed-root load −46%/−59% paired time, −37%/−36% allocation; 4/5 and 5/5. Zero-descriptor 1,456 → 1,032 B and near-flat timing. |
| Grow stored-member scratch only as needed | Valid Concat graphs 66,040 → 528 B, 264,826 → 3,192 B and 4.24 MB → 0.17 MB; paired wall −96/−93/−62%. This isolates content reconstruction, not packed CAS I/O. |

Across real compacted SQLite, CAR, Merkle and TAR, allocated bytes barely moved and warm packed times were mixed. Baseline supports direct 4 KiB only in the SQLite/CAR controls; Merkle and TAR direct whole worked. Short TAR trials slowed 31% (1/5 faster); 180-operation confirmation did not reproduce it: paired −10% with one worker (4/5) and −1% with four (3/5). No stable general packed or signed throughput gain.

Not selected: RWMutex gave mixed 4-way cache hits, embedded ancestry reduced allocation calls but not total bytes, and the one-byte recipe varint was sensitive to build/control noise with unchanged allocations. Their source and exact controls are retained.

Every selected variant preserves complete SHA/content proofs, root CRC, exact source reads, recursion/decode budgets and durable publication. The shared packed corpus is deterministic but synthetic store setup; scope excludes real remote stores, kernel-cold I/O and multi-host validation. See METHOD.md, REPRODUCE.md and raw/.

Qualification: 21 focused and 12 race-targeted tests passed (including the existing signed cross-mode transcript); 123,413 generated valid recipe fuzz cases passed, as did vet and the standalone stdlib build. Standalone FIFO patch separately passes the stock-failing check. The MA28 + LR18 + MA29 stack also matched all four prior native wire and stats receipts.
