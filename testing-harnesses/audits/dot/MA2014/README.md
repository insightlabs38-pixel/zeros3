# MA2014: ordered whole-index reuse on DF80/DF81
Pinned `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Observer runs
after a successful index build. It records the exact matcher params,
ordered base SHA-256s and lengths; charge includes table + source
capacities. A table from a reordered or differently sampled union is
not equivalent. Hooks are test-only and timing is not interpreted.

For curl and nginx release-file histories, real uncached B7 region
plans are identical to the uninstrumented plans in signature, feature
and encode counts. Curl produced 110 builds (11 unions), nginx 136
(5 unions), at each MaxBases=2 and 4. None of the 8/24/48 MiB
completion-order simulations had a hit in either all-build or
union-only mode. A cache against the exact ordered base set does not
cover these trials; no production cache added. This does not rule out
shared members between distinct unions or concurrent inflight reuse.

[LoopDelta (2025)](https://ranger.uta.edu/~jiang/publication/Journals/2025/ACM-ToS(LoopDelta).pdf)
and [Cross-Backup First (2026)](https://doi.org/10.3390/electronics15204712)
study base selection/retrieval, not reuse of one exact ordered matcher
table. Later measure possible reuse of each unchanged member's sampled
anchors separately, while preserving insertion order and charging bytes.

Recreate curl and nginx stores using MA1958's seed test and LR620's
archive hashes. Set `MA2014_STORES` to a disposable copy with both
subdirectories. Apply the generator to pinned temporary zeros3.go,
copy test, then run `go test -short -v -run '^TestMA2014CurrentMatcherIndexReuseOpportunity$' -count=1`.
