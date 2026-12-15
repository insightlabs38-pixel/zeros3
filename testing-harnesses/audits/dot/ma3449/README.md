# MA3449: sealed exact shortlist with bounded score-map reserve
Standalone alternative to MA3439, pinned to DF104/105
`b82b981af56f90bbc8201e3eb055948b738b2ffa`. Uses the same bounded
exact rank and a capped transient capacity hint for overlap scores.
No ranking, base eligibility, indexed lookup, output encoding,
cache key, storage mode or format change.

Nine ordinary/eight runtime race groups passed, including 2,304
exact comparisons to the unchanged full-sort branch, native
optimizer application/revert, real index/alias and corruption
refusal. Both Linux artifact hashes and exact inverse passed.
MA3440 curl and MA3446 CMake price this additional reserve
separately: allocation transferred; latency only clearly favored
the dense curl workload. Do not stack this with MA3439.
