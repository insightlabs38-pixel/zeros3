# MA118 active: CLR string boundaries and identity work

Input: MA117 preferred SHA-256 4216385e645a78692304b98801ee91cbd453b499a8e1f9db1211a6d097176200; LR69 remains a separate research patch. DF43 upstream e99493062b858dbace81cf16eac7adbcb1826c4a still active. Anchor DF42 zeros3.go lines 138643–138674: chargeIdentity and prepareStringBounds, including bounded dependent strAt and exact suffix setup.

1. Characterize the actual String heap NUL density, short suffix distances, repeated lookups, and work-limit charging on independent release files. Separate preparation from per-reference streaming and steady resident memory.
2. Compare exact dense and sparse NUL scans (bounded count chunks, direct IndexByte runs), short bounded in-heap scan with exact binary fallback, and candidate interval bucket acceleration. Test packed output coordinates, empty heap/tail, near-boundary suffix, capped entry count, state retention on rejection, and exact work charge on cache hits.
3. Preempt no useful engine work: keep separate measured variants, including losing ones. Require a wider real win or meaningfully cheaper work without wire/identity drift. Retain original on any unproven shape. Publish exact patch, test code and receipts only to audit/dot.
