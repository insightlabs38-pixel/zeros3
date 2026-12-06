# LR131: Lower-cost bucket boundaries, not weaker fingerprints

Test whether two adjoining monotone row bounds can be stored more cheaply
than the uint32 table without changing rows, fingerprints, digest checking
or disk format. Compare byte offsets and bounded wide groups, 16-bit groups,
and unary + sampled Select against stock. Check every interval and use stock
full fingerprint spans. Exercise two seeds, forced skew/overflows, multi-
million row cases, and native shared reads on 4 ext4 runs. Preserve tested
code and report native cost separately from boundary-only and synthetic
span timings. Honor exact fallback on geometries where compression grows.

Read full primary studies. SPIDER (SEA 2024): interleaving and select
prediction; Orzo (SEA 2025): compress small monotone offsets in mixed-width
cache-line blocks, with hardware word select; hybrid bitvectors (SEA 2026):
adapt block encoding; sample trees (ESA 2026): bounded select with packed
inventory. This experiment adapts, not reproduces, their data structures.
