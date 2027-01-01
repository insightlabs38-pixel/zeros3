# DF249 state

- Status: **ACTIVE**. Contributor slot 2 of DF248-DF251; DF251 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df249-f1cd1b446335. Lease claimed 2027-01-01T07:09:57Z, expires 2027-01-01T10:09:57Z.
- Baseline pin: research/next 9df15d5785cf8b538df4eba2d986efd1df62c1fb (DF244_COMPLETE DF245_COMPLETE DF246_COMPLETE DF247_COMPLETE
  DF244_DF245_DF246_DF247_INTEGRATED, all leases released), engine blob 022cfe98.
  Gates there (DF247 raw/gate.txt): fast and authority PASS on the frozen binary, each after a first run that failed through its log directory.
- Predecessor slot DF245: DF245_READY 1c92de24, released, integrated in the pin. No recovery needed.
- Section 16zz11 and the seam as DF251 proposed.

## Chosen (active; developed in zz_df249.go, folded into zeros3.go as section 16zz11 at the freeze; its head comment is the format)
- A vector index is a derived record collection (note `zeros3.ann/1`): definition, state, row -> vertex, pages of codes, pages of links, dead, entries.
- One flat graph (no HNSW levels), entries half by chance and half farthest-first, twins for equal codes, every vertex led to; 8 or 16 bit codes chosen
  from the data; new rows in a tail that every question reads; dead ones walked through; built again at a quarter dead. Prototype: raw/proto.txt.

## Interfaces for DF248, DF250, DF251
- `AnnCreate(VectorIndexDef, AnnRefreshOptions{Source, Gen, Rebuild})`, `AnnRefresh(id, ..)`: Source names a stage or fork whose generation is meant; afterwards the
  index answers by contents for whatever generation holds the same rows. `AnnFor(id, root)`, `AnnList(source)`, `AnnVerify(id, gen)`.
- `AnnSetReport(id, json)` / `reader.Report()`: key 00 'r', at most 64 KiB, carried on by refreshes and builds.
- `reader.Search(ctx, src, AnnQuery{Vector, K, Effort, Read, Match, Scan})` -> exact distances read from rows, `Complete`, `How`; `AnnNearest` adds the exact scan for stale
  ones; `AnnScan` is the exact answer without an index.
- For DF250's `nearGraph`: `Nodes, Entries, Links, Tuples (keys without the part byte, live), Node, Measure` (estimates in the metric's own units).
- Transactions: `indexes` takes vector indexes too (`annFollow` in indexNext); refused, with nothing committed, when the index must be built again.
- Metric names and distance bits are DF248's (`l2sq`, `ip`, `cosine`). Vectors come from `annPlan.vector`, the one place to change for `vector(float32,D)` fields.
