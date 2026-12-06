# LR86: packed flags for verified destination-copy probes

**Qualified research alternative, not selected.** Preferred source remains MA141 SHA-256 37215057f621d7331aff03b48d7a0ec342e46033e7670db0d2575c671f8dd4a2 on closed DF44. No production path or persistent format changed. Four primary papers informed the byte/bitmap/sparse/run comparison; see SOURCES.md.

The carry planner must preserve order and verify every candidate copy. It retains one temporary boolean flag per attempted record until the worker pool joins. The prototype stores those flags in uint32 words; each worker job still owns exactly the old 32 adjacent records, then the joined caller visits only needed ordinals. Trailing partial-word bits are masked; whole-array carry still reuses the original input; sparse subsets are right-sized as in MA141.

225 conversion and 135 fused benchmark samples cover five patterns at three sizes. At 262,144 rows, fused byte flags allocated 262,144 B, versus 32,768 B for either word width. The following are **fused 32-bit versus byte** median ns/op ratios, with cheap probes rather than disk reads:

| Flag distribution | 32-bit relative CPU time |
|---|---:|
| All verified existing | 1.09× |
| Random sparse missing | 1.80× |
| Clustered sparse missing | 1.31× |
| Half missing | .67× |
| All missing | .49× |

The additional conversion-only experiment was often slower because pre-existing byte flags already have a cheap clone/scan, so compression only helps if the producer writes words directly. The interval control used roughly 1 KiB for long sparse runs, but was slower to build/iterate; random holes took much more. The sparse ordinal list ballooned above 2 MB on a half-dense workload. 64-bit words traded another worker-block change for no additional allocation reduction.

**Native mixed partial-word proof:** 402 real source records, 174 known valid loose copies, one replacement/retirement, 15,086,646 bytes written. Resulting pack identity and verified logical objects matched exactly. Focused locality, duplicate copy, corrupt-source fallback, rebalance and pipelined crash suites passed. The code does not skip proof or reuse an unverified result.

Leave byte flags in the preferred build: unlike MA141 this saves only ~224 KiB even at the synthetic 262k width, and sparse direct capture has a real CPU penalty. Keep the experimental patch, exact ordinal harness and potential large/dense threshold for a source that profiles as mask-bound. Next MA142 targets a larger I/O cost: reuse already-owned worker handles across destination proofs, while keeping every verification.
