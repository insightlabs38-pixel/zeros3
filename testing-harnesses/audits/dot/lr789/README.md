# LR789: byte-budget next-use bounds for whole verification

ZeroS3's DF89/90 whole-verification planner knows future uses. Its
farthest-next-use eviction respects bytes but does not minimize reads
or bytes when chunk sizes differ. The separate MA2698 work preserves
that policy exactly while testing bounded priority-queue bookkeeping.

References: [Berger, Beckmann and Harchol-Balter, SIGMETRICS 2018](https://www.cs.cmu.edu/~dberger1/pdf/2018PracticalBound_SIGMETRICS.pdf) formulates byte-budget bounds with flows; [Wang et al., TPDS 2024](https://ranger.uta.edu/~jiang/publication/Journals/2024/IEEE-TPDS%28Beyond-Belady-Yu%20Liu%29.pdf) distinguishes byte from object misses; [Tanvir and Kesidis, October 2026 preprint](https://arxiv.org/html/2610.21035v1) evaluates causal size-aware policies; [Lee et al., Google Research, June 2026](https://research.google/blog/optimizing-cloud-economics-with-linear-elastic-caching/) motivates distinguishing memory-time from heterogeneous miss costs. These are distinct objectives and systems, not evidence of a ZeroS3 speedup.

`node model.mjs` computes separate exact finite-horizon optima by
enumerating cache states for tiny traces. It compares the existing logic
to a deliberately simple alternative that prices the whole set of
displaced entries. The 41 original cases and 72 later cases are synthetic;
the holdout varies sizes, phase structure and stationary access patterns.
For equal-size cases the stock simulator reaches both exact optima.

At capacity 8 with sizes 6, 4 and 4 on `ABCABC`, farthest-next-use
gives five reads / 22 logical bytes; the exact optima are four reads /
20 bytes. Both scoring variants still miss that simple counterexample.

Across 113 lanes the current policy misses both optima in 91.
The read-first score has 87 wins / 0 losses for read count, including
58 / 0 on the holdout; the byte-first score has 78 / 7 for logical bytes,
including 56 / 4 on holdout. One periodic lane trades 90→81 reads for
600→609 bytes. This is an opportunity to test, not a policy decision:
use authentic verification sequences, physical pack bytes and I/O time,
and measure scheduling overhead before retaining any implementation.

