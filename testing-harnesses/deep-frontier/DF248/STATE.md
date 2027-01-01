# DF248 state

- Status: **DF248_READY**. Report: README.md. Contributor slot 1 of DF248-DF251; DF251 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df248-67a0d757afed. Lease claimed 2027-01-01T07:04:45Z, expires 2027-01-01T10:04:45Z; RELEASED 2027-01-01T08:23:16Z with this READY checkpoint, no renewal follows.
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
- Request: `where`, `index`, `max_read`, `within`, `fields`, `base64`; the reply says `contents`, `kind` exact, `complete`, `selected`, `stats`.
- Differs from DF251's seam: the vector's bytes are not in the row but the row commits to them; metrics are l2sq, ip (negative), cosine.

## For DF251, at the merge
- Merge keys: blocks (30) never go through recMergePlan; `typedMerge.finish` makes them anew (`vectors`, `vecOps`). Any other writer of typed roots must put rows through
  `stage`, or call `stageRows` + `vecOps` once for all changes of a generation, and carry `RecordsRoot.Vectors` (recTyped.vectors) with Schema and SchemaHash.
- A row's change of vector shows in the row's bytes, so diffs and indexes over the part 10 see it; to read a changed row's vector use `TypedReader.Decoder([field], false)`.
- RecordsQuery found by an index, unsorted, keeps 65,536 rows a page: whoever turns a filter into a set goes on with Next (VectorNearest does).
- Fixtures changed: recTyped literals in zeros3_df244_test.go, TypedType literals in two DF247 tests (new struct fields). typedAPIVersion is 2.
- `RecordsRoot` has UnmarshalJSON now; recValue hashes a value of one chunk once.
- Not regenerated: source map lines (the row of 16zz10 is in srcmap.py), producer sums (TestDF45ProducerIdentity waits for the combined tree), test costs (seconds: raw/tests.txt).
- Not run, by assignment: scripts/validate.sh in any form.

## Candidate
Source commit 3e0f29209fb4892c28ec05f3c3791497251b0a43 (later ones change only this directory). zeros3.go blob bb4a9e9592b79dfdba2342c90b7a2c3433c89aa4, sha256 9b4a52107c03fbccc9ca9c39ccf68ceb1dc36269d6ea0e42b397268b24318d3d; zeros3_df248_test.go blob ba4387515aa4e13aa17e2790b2eaa1e54399559b;
zeros3_df248_lab_test.go (tag df248lab).
