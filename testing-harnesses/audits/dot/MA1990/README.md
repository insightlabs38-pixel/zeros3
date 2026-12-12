# MA1990 — exact bundle trailer membership costs

Four rotated pairs per size, valid stock JSON framing. Compared
sequential full member equality against binary search by offset
only when offsets are strictly increasing, followed by full
member equality. Unsorted input retains the old exact lookup.
The timing includes JSON parsing and checks all returned members,
not remote GET, object hashing or a full verify operation.

| Requested every record from a sorted trailer | Stock → binary median CPU |
| --- | ---: |
| 96 members | 38.3 → 36.1 µs |
| 384 members | 192 → 160 µs |
| 2,048 members | 2.08 → 0.88 ms |
| 6,144 members | 15.90 → 3.90 ms |

Sparse queries paid less to begin with; 384 members with a small
subset were essentially unchanged. Shuffled controls generally
did not improve. The largest actual bundle in the LR631
source-archive holdout had six members. Preserve this experiment
for unusually wide real bundles rather than changing the verifier
by default.
