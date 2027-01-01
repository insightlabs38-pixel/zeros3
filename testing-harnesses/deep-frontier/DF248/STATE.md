# DF248 state

- Status: **ACTIVE**. Contributor slot 1 of DF248-DF251; DF251 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df248-67a0d757afed. Lease claimed 2027-01-01T07:04:45Z, expires 2027-01-01T10:04:45Z.
- Baseline pin: research/next 9df15d5785cf8b538df4eba2d986efd1df62c1fb (DF244_COMPLETE DF245_COMPLETE DF246_COMPLETE DF247_COMPLETE
  DF244_DF245_DF246_DF247_INTEGRATED, all leases released), engine blob 022cfe98.
  Gates there (DF247 raw/gate.txt): fast and authority PASS on the frozen binary, each after a first run that failed through its log directory.
- Predecessor slot DF244: DF244_READY 975a359f, released, integrated in the pin. No recovery needed.
- Section 16zz10, as DF251 proposed.

## Selection
- Compared: (a) vector bytes inline in rows (1.5 KiB rows of 960 elements go to a chunk each; every scan of metadata reads them); (b) one record per
  vector apart from the rows; (c) packed blocks of many vectors apart from the rows, row names its vector by SHA-256. Taken: (c).
- Kernel screen on real rows (Go 1.27 without SIMD): rows together with an exact early stop 3-4 times the plain loop, u8 coding 10 times;
  column groups (SoA) gain nothing. So blocks are row-major with the least exact coding (u8, float32, float64).

## Interfaces (section 16zz10; the format is its head comment)
- Type `vector(float32|float64,D)`, `sparse(...)` of a typed field. TypedValue.B is the canonical little-endian bytes; TypedUnread when left out.
- `t.Nearest(ctx, &VectorSearch{...Only: ascending tuples})`, `t.Exact(ctx, field, metric, query, tuples)` (rerank), `t.Vectors(ctx, field, after, fn)` (stream),
  `NewVectorProbe`, `VectorRows.Distance(p, i, most)`, `VectorDistance` (the definition), `VectorCandidate{Tuple, Distance}`, `s.VectorNearest(ctx, *VectorRequest)`.
- HTTP POST records/typed/nearest; CLI typed nearest | import-vectors | export-vectors. Feature `recordsvector`, root version 3 (`RecordsRoot.Vectors`), map key byte 30.
- Differs from DF251's seam: the vector's bytes are not in the row but the row commits to them; metrics are l2sq, ip (negative), cosine.
