# DF261 state

- Status: **DF261_READY**. Contributor slot 2 of DF260-DF263; DF263 integrates, qualifies and publishes. Not the final qualifier. Report: README.md.
- Owner token: df261-f1d3901e583f. Lease claimed 2027-01-01T23:04:44Z, RELEASED 2027-01-02T00:26:45Z with this READY checkpoint; no renewal follows.
- Baseline pin: research/next 9f0f38aced86379b42679a17ed013d0561de3b79 (DF256_COMPLETE DF257_COMPLETE DF258_COMPLETE DF259_COMPLETE
  DF256_DF257_DF258_DF259_INTEGRATED at 828e73ff, all leases released), engine blob d73fae9053e9de0fa35dbe0f09625b228c1411e1.
  Gates there (DF259 raw/gate.txt): fast first FAIL (fixture of TestDF229Interrupted), repaired; fast PASS 245 s, authority PASS 1312 s in full on 9f60d09c.
- Predecessor slot DF257: DF257_READY ed30ea26, released, integrated in the pin. No recovery needed.

## Candidate
- zeros3.go blob 2c836f4a94a28a2a83401dd74632f1f210a496c3 (sha256 0ef1d0f5ad3562ac3769806ab7a6fa1e33330090f3fc091f32ee0956fe348dea), zeros3_df261_test.go blob de34333645874242dec68ea79659a071dcf7a6aa,
  lab zeros3_df261_lab_test.go blob e4d59c38 (tag df261lab). Nothing of DF261 is pending.
- Evidence: raw/tests.txt (seconds of the new tests for the registry), raw/defects.txt, raw/judge.txt, raw/lab.txt, raw/model.txt, raw/peers.txt.
- Not run, by assignment: scripts/validate.sh in any form.

## Interfaces (section 16zz23; rules are its head comment). Names begin with adj or Adj
- `AdjFor(ctx, id, sourceRoot, bridge)`: a reader for exactly these records (0: no bridge, -1: up to adjBridge edits), or errAdjStale. `AdjOpen`, `AdjCreate`, `AdjRefresh`, `AdjVerify`, `AdjList`, `AdjPrune`; `AdjSelect` for one vertex by value.
- Numbers: `Vertex(IndexValue) (n, known, err)`, `Name`, `Names` (many at once), `Labels`. They hold for one reader only. `it := x.Iter(in); it.Seek(n, labels); it.Next()`: `Neighbor`, `Label`, `Edge` (the record's key),
  `Include(i)`, then `Err`. `Expand` for a frontier, `Degree`, `Edges` as a RelOp (from, to, edge, label, included). A reader serves several goroutines, an iterator one.
- Order is (label, other end, key) by numbers. Who wants edges by ID (DF263's seam) sorts a vertex's list.
- **DF260**: `AdjacencyDef{Source: graph, Format: "graph.edges", Include: properties}` needs nothing else: ends are vertex IDs, labels the numbers of types, a key is what GraphElementOf reads. An undirected type is met by asking both directions.
  code/graph_test.go.txt (with helpers of zeros3_df260_test.go) is a test to take. Command: `records adjacency create GRAPH -format graph.edges`.
- **DF262**: code/traverse_test.go.txt has `trvAdjacent`, a TraverseSource over an AdjReader for typed edges, to take into TraverseOpen beside "keys" and "index"; it falls back where a field is only in the rows.
- **DF263**: `Indexes` of a transaction's root take an adjacency index; code/insert.py puts the section into another engine.

## At the merge
- Changed outside of the section: `volState.adj`, `idxDerived`, `indexNext`, `recordsOp` (adjacency/), `ownerOps`, `ownRecords` (list), `recordsErrorCode` (six rows), `recordsUsage`, `runRecords`. All are added lines or words. No journal record, store feature or root.
- Not regenerated: producer sums, test costs, the source map, whose row would be: "Adjacency: the edges of a graph by their ends, outgoing and incoming, in compressed pages bound to one generation (`zeros3 records adjacency`, DF261)".
