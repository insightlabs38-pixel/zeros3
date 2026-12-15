# MA3980: one-stamp namespace projection memory bundle

Compose the clean bounded sparse hash tree (MA3970) and the
short-only digest preimage (MA3974) from pristine DF108/109.
Relative keys, position IDs, both branch and hint widths,
roots, signed scope/token behavior, authority proof and wire
semantics are unchanged. The growth case promotes the existing
96-row cache entry at 160 rows and the 2-entry eviction still
rebuilds densely with exact signed plans.

Six ordinary and five race runtime groups, producer stamp,
Linux amd64/arm64, and exact forward/inverse bytes. Use this
one patch instead of stacking the standalone stamps. MA3972
measures cold/warm signed tree behavior and MA3962 prices hint
construction separately; we do not add those allocation or
elapsed estimates together. Not rebased onto DF110/111.
