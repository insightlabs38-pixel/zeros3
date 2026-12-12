# MA1880: Qualified DF79 parity scratch patch

Applies to engine Git blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`.
Generation allocates only the scratch needed up to one parity block,
reuses the checksum list, and snapshots the SHA-256 state at the end of
the body before hashing the existing footer. Restore sizes scratch to the
verified sidecar/pack geometry. Sidecar bytes, checks, and publication
order are unchanged. MA1878 is the four-arm resource comparison.

The patch applied with zero fuzz. Three focused checks and the two
affected race checks passed, including the existing exact pack recovery
and refusal test. Both Linux architectures built; producer identity was
updated while the producer sums remained unchanged. This is targeted
qualification, not the full suite.
