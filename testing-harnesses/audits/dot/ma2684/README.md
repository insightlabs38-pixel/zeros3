# MA2684: bounded scratch for cold projection digests

Standalone patch against the pinned DF89/90 engine, `fdb3c553890488ad1c9da2f38c94a96513e60944`.
Use 256 bytes of call-local scratch for each short, canonical content/entry
digest message. Larger messages still grow normally. No wire, proof layout,
cache policy, generation, or persisted-byte changes.

Five isolated repetitions of both digests together, median ns / B per pair:

| Input shape | Stock | Scratch |
|---|---:|---:|
| 12 | 555 / 384 | 365 / 0 |
| 48 | 819 / 896 | 429 / 0 |
| 156 | 1,184 / 1,216 | 780 / 512 |
| 180 | 1,244 / 1,344 | 1,097 / 1,024 |
| 4,096 | 7,717 / 9,984 | 8,026 / 9,728 |

Exact old/new digest comparisons and both randomized and signed replication
tests passed normally and under the race detector. The wide control showed
a small timing loss; these are digest microbenchmarks, not cold namespace
construction or replication speedups. Measure authentic cold builds with
dense/sparse and short/long metadata before folding this into the sealed bundle.

Run with `bash ma2684/run.sh`; stock comparison is extracted from the pinned
owner engine and kept beside the patch and receipts.
