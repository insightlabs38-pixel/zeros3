# DF63 Git representation storage and retention review
- [MA853 physical native storage](MA853/RESULT.md) measured ordinary policy after compaction, not just a simulated dedup ratio. Two overlapping corpus groups saved 37.2% and 41.0% of allocated regular-file bytes while both layouts were retained.
- [LR385 component accounting](LR385/RESULT.md) explains the boundary: DEFLATE streams are shared, but exact recipes are pack-specific; each equal-width OFS/REF pair shares its exact content-addressed index. A projected gain for the combined corpus does not imply a gain after TTL removes a mirrored form. Visible deletion did not expire history.
- [MA849](MA849/RESULT.md) gives pinned natural archives for reproduction; [MA842](MA842/RESULT.md) gives SHA-256 pack controls. See [DF63 Git read/cache portfolio](DF63-GIT-PACK-REVIEW.md) for the unrelated CPU and range paths.

- [MA855](MA855/RESULT.md) genuinely expired the older format and recovered/reopened the survivors: controlled packs still save 13%; natural single-format survivors use 14.3% more than CDC. Verified explicit revert removed that penalty in the test stores. [LR386 exact digest matches](LR386/RESULT.md) separate pack-specific recipe bytes from already-shared indexes.

- [MA856](MA856/RESULT.md) shows **fresh admission needs no correction** on the same surviving sets: four dual-width REF representations remain physically beneficial; natural REF-only rejects all three at both tested thresholds. Reassessing cohorts after expiry is the relevant open decision.
