# MA3424: combined shared-reopen read and allocation patch
Sealed on DF104/105 `b82b981af56f90bbc8201e3eb055948b738b2ffa`.
Combines MA3396 and MA3416; do not stack with either version.
The two independent runtime witnesses match exact signed reads with
logical covered-journal tail 74.7 KB → 1.52 KB, and 384 independently
authenticated unit frames with unchanged verification and ownership.

Seven ordinary/six runtime race groups passed, including refusal,
in-flight, degraded and partial groups. Exact forward/inverse and
both Linux builds passed. The standalone whole-open allocation
holdout and tail read-size holdout are different scenarios; no
additive throughput or physical-device read claim.
