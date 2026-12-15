# LR931: move computation, not the captured state
[FlintKV v2 (September 2026 preprint)](https://arxiv.org/html/2607.02401v2)
moves preparation outside its combiner's critical section but
rechecks what may have gone stale before publishing. It is
not evidence about ZeroS3's POSIX durability. A separate
[2026 latch comparison](https://globals.ieice.org/en_transactions/information/10.1587/transinf.2025EDP7108/_f)
benchmarks different synchronization modes under real
concurrent updates. ZeroS3 does not need a new lock for the
narrow completion case: it already captures immutable part
pointers before unlocked compilation and hashing.

A finite model exhausts 160,000 four-position logical states
and 640,000 replacement positions after capture. Detached
verification of the same snapshot preserves stock results.
Two incorrect alternatives differ: checking sizes before
later request identity checks changes 27,807 exact outcomes;
rereading live parts after release differs in 218,214
replacement-position cases. These are abstract negative
controls, not existing bugs or native timing evidence.
Price both lock hold and wall cost including early error
paths; a snapshot can cost more when a request ends quickly.
