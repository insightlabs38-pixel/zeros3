# MA2729: qualified pack-only maintenance candidate

Rebuild on owner commit `690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd`
(engine blob `fdb3c553890488ad1c9da2f38c94a96513e60944`). This combines
stable bounded source selection (MA2719), directly indexed per-tier
consolidation (MA2723, not the intermediate MA2720 implementation),
seed-exact sample offsets (MA2721), and finalized batch views plus
post-probe carry filtering (MA2726/2728). It has no verification changes.

Zero-fuzz application matches the sealed engine blob
`2c412f99ab369a019bdc10287a9261d6c5c71abf`.
Generated source map/stamp updated; producer closure hashes unchanged.
15 focused tests, nine race tests and Linux amd64/arm64 builds passed.
The tests include real selected, rewritten, merged and sampled packs,
preserving input order, read-budget accounting and exact reopened chunks.

This is a candidate, not a throughput recommendation. MA2732 measures
72 paired whole maintenance applies on the exact baseline and this
sealed engine, using a gate recorded before those measurements.
