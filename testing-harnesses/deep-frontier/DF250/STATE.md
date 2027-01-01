# DF250 state

- Status: **ACTIVE**. Contributor slot 3 of DF248-DF251; DF251 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df250-73f904580be3. Lease claimed 2027-01-01T07:08:24Z, expires 2027-01-01T10:08:24Z.
- Baseline pin: research/next 9df15d5785cf8b538df4eba2d986efd1df62c1fb (DF244_COMPLETE DF245_COMPLETE DF246_COMPLETE DF247_COMPLETE
  DF244_DF245_DF246_DF247_INTEGRATED, all leases released), engine blob 022cfe98.
  Gates there (DF247 raw/gate.txt): fast and authority PASS on the frozen binary, each after a first run that failed through its log directory.
- Predecessor slot DF246: DF246_READY 8011d3a6, released, integrated in the pin. No recovery needed.
- Section 16zz12 and the seam as DF251 proposed.

## Seam, as DF250 needs and gives it (first proposal; names conceptual)
- **Filter given**: one predicate (16zz9 `QueryExpr`) on one generation, as (a) the set of matching tuples, made by key ranges, a secondary index or a
  scan, and (b) a test of a batch of tuples by point reads, when a set would cost more than the search. Three-valued: only true is a match.
- **Walk**: a filter inside a graph search changes the walk (ACORN: only matching nodes are measured, the others only lead on), so a callback on
  finished candidates is not enough. DF250 owns the filtered walk; of DF249's reader, opened for a source root, it needs primitives:
  `nodes() int`, `entries(query) []uint32`, `links(nodes []uint32, each func(node uint32, links []uint32)) error` (bottom layer),
  `tuples(nodes) []string`, `node(tuple) (uint32, bool)` (a matching row as a start), `measure(query, nodes, out []float64)` (exact or estimated).
  If DF249 searches with a filter itself, `search(query, k, effort, match func(tuples []string, ok []bool) error)` serves as the weaker form.
- **Of DF248**: a field's vector of rows by tuple in batches (ascending), and its distance. Until then: `binary`, little-endian float32.
- **Route**: exact over the matches (complete) where it costs no more than a walk; else the walk, whose measured rows are bounded by the matches; it goes
  over to exact when the walk runs dry. Request `records nearest` / `POST nearest`, section 16zz12. Nothing under `zeros3 vectors`.
