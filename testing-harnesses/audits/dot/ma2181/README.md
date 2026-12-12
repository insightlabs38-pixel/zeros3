# MA2181: Integrated DF81 grouped-authority and planner portfolio

This single patch starts from pristine DF81 4074ce8cc838b1dfee37962979978d1adcefa1ea (engine 35aa81b3156f777d4d929b35fd3ea93998caff60) and yields engine fc122d6b48239f3c603782d879bb5196190920be. Apply instead of, not over, MA2160 or the standalone components. It updates one existing test fixture keyed to the reader representation.

Adds wide grouped writer framing (MA2162), validated wide generation lookup with bounded complete piece decoding (MA2174 includes MA2167), typed incumbent planning (MA2170), equivalent local/current reporting (MA2177), and reuse of fresh CDC prices on cold plans (MA2179) to MA2160. Source identities are regenerated once. C, O and P cache keys may refresh once on installation; no on-disk object format, cache payload format or policy default changes.

The timings in the individual reports are workload-specific. This combination is a correctness and integration qualification, not a benchmark aggregate. The idle-reclaim policy, partial probe cache, repeated-chunk price memo, and alternate CRC arithmetic are intentionally excluded.

Thirty-six focused cases, 33 targeted race cases, 144 exact pinned proof/layout rows, 54 byte-exact signed responses, both Linux builds, and independent portable application passed. Focus includes the prior long DF42 windowed test; its race check was completed earlier on the same reader. This is targeted integration qualification, not a claim to have run the full root suite.
