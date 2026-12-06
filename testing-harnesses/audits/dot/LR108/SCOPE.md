# LR108: portable snapshot bundle inventory mechanisms

Move away from the J2 queue after MA170. Partition full and thin bundle
planning, source manifest rereads, hashing, emission and verification
using real sealed stores. Compare occurrence sorting to exact digest
maps, digest-prefix partitioned sorting, and bounded sorted-run folding
using controlled repetition and drift. Protect uniqueness, conflicting
length refusal, digest ordering, exact snapshot/manifest identity, and
all native verification. Preserve the existing wire format. Use recent
primary literature for independently useful ideas, not as benchmarks.
