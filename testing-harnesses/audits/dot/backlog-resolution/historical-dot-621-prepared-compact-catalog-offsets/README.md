# Unit 621 — compact decoded native catalog offsets
Independent DF159 owner patch. Native archive catalog members already have bounded decoded size and exact declared line count. Replace retained per-line slice headers (24 bytes each on amd64) with 4-byte offsets and immutable decoded data. Preserve exact first ordinal mapping, original newline-terminated count check, per-line bytes/capacity, 3-member cache, synchronization, member digest, exact archive roots and all checks. Actual native mixed snapshots plus volume/tree verified; compare every catalog line against stock split, concurrent owned local positive reads, direct indexing allocations and CPU on actual catalog members and controlled JSON lines. No format or admission change; this is only a candidate until native normal/race/identity/replay.


Exact original historical artifact sha256: 3b455d9c939eabe7964359a16955962bded810fe559ae992e1f4292162b1088c. Independent study or checkpoint; not a cumulative patch.
