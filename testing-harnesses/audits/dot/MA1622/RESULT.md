# MA1622: combined multipart page workspace and bounded replay memo

Pinned DF73/74 base `6a060cad098a2347326645d02fff33bf072a0d93`,
engine blob `e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5`.
[Use this patch](multipart-page-replay-df7374.patch) instead of
stacking with [MA1618](../MA1618/RESULT.md). The explicit opt-in
page layout is unchanged. Keep the last-roster fast path and
up to four additional verified replay rosters of at most
4,096 refs, keyed by exact digest and total size. The memo is
discarded with the rest of replay scratch at open completion.

[MA1620](../MA1620/RESULT.md) measured 32 -> 8 page reads and
921,712 -> 646,576 allocated bytes on actual interleaved signed
uploads. [MA1619](../MA1619/RESULT.md) separates adjacent,
alternating, cycling and unique roots. No general claim for
all replays or whole-upload throughput.

The combined patch passed four normal/three race tests: native
page identity across J2 restart, multiple leaves, 16 interleaved
signed parts and exact signed list/GET checks, plus full object
proofs. Both Linux builds, zero-fuzz application, identical
producer checksum table and regenerated overall seal. No new
mode, persistence or weaker validation.
