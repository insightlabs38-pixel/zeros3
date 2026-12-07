# MA439: reuse dense bitpatch source vectors
A scratch vector with up to 4,096 source references can be reused per operation after clearing every slot that could retain a body. It is not a cache of source contents. Keep authenticated layout caching fixed across the two benchmark arms.

Across the six-frame native fixture, sparse 4 KiB read allocations fell 133,473 → 35,184 B/op and dense 4 KiB fell 691,426 → 593,409 B/op. Median dense time rose 585.50 → 612.08 µs; whole time was close, and each retained vector itself costs about 96 KiB between uses. Exact source requests, randomized concurrent reads and failure/recovery checks passed. Existing GF2/GF8 and DF45 controls passed. Keep as isolated evidence rather than selecting a default. No format, checksum or bounds change.

Apply to selected MA435. Copy this test alongside MA428/429's fixture helpers and MA430's native test.
