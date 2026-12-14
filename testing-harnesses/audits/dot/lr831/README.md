# LR831 · Inline sparse DF93 hits, but target the larger root roster first

[Gupta et al., PVLDB](https://www.vldb.org/pvldb/vol14/p2491-gupta.pdf)
describe how very short in-memory graph neighbor lists make
fixed or directly accessible encodings attractive. The
[2026 compressed multijoin-index paper](https://doi.org/10.1016/j.is.2025.102647)
separately treats space/time trade-offs for graph index layouts.
ZeroS3's per-request temporary hits are not an index, and cannot
skip reading or verifying a manifest based on predicted sparsity.

Replay exact DF93 hit sets with separate unreadable/empty cases,
alias roots, repeated positions and equal root labels. Model one
signed int32 per manifest: zero means no hit, positive inline
singleton, negative multi-hit spill. All six exact pair/count
oracles match. At 20k sparse manifests the lower bound is
500.5→80.2 KB; dense multi-hit goes 805.9→733.1 KB before
capacity and concurrency are charged. This is too small to
prioritize against the entire query.

Next measure a larger transferable layout: retain only the
manifest ordinal per already-owned current/history/snapshot
root rather than copying root descriptors into a second array.
Keep full manifest verification, root identity construction,
multipart and count semantics. Neither model predicts latency.
