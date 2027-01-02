# DF260 state

- Status: **DF260_READY**. Contributor slot 1 of DF260-DF263; DF263 integrates, qualifies and publishes. No broad gate was run here (fast and authority are DF263's).
- Owner token: df260- (its random part stayed empty: xxd is not on the machine; no one else claimed the slot). Lease claimed 2027-01-01T23:05Z, RELEASED 2027-01-02T00:43:30Z with this commit; no renewal follows.
- Baseline pin: research/next 9f0f38aced86379b42679a17ed013d0561de3b79 (DF256_COMPLETE DF257_COMPLETE DF258_COMPLETE DF259_COMPLETE DF256_DF257_DF258_DF259_INTEGRATED,
  all leases released), engine blob d73fae9053e9de0fa35dbe0f09625b228c1411e1. Gates there (DF259 raw/gate.txt): fast 245 s and authority 1312 s, both PASS on 9f60d09c.
- Predecessor slot DF256: DF256_READY, released, integrated and published. No recovery needed.
- Candidate: zeros3.go blob d69a6bb849618a33ce08c177a414697e798bf189, zeros3_df260_test.go blob e9d42b0187ddcded8fdfe5a09805369cfebdc891. Receipts in raw/ are of these, but for the timing of the old whole check (raw/lab.txt says so).

## Selected scope
A graph is one record collection (section 16zz22, `zeros3 graph`): schema, vertices, edges by source, ways in, places, keys, labels in one map under one root, guarded by the root's note and the store feature `recordsgraph`.

## For DF261, DF262, DF263
- **Open**: `Store.GraphOpen(id, gen)`, holds the generation until Close; `Root().Commitment()` and `Root().Contents()` bind what is derived from it. `Schema`, `Counts`, `NextIDs`, `Types`, `TypeName`, `Undirected`, `Type`, `Label`, `LabelNames`.
- **Stream**: `Vertices(GraphScan{Fields, Sizes, After, Label}, fn)` by ID; `Edges(GraphScan{Fields, Bare, After}, fn)` by from, type, to, ID: a CSR as it comes. `Place()` goes on from an element, in other generations too. End a scan with `GraphStop()`. What fn gets is lent.
- **Adjacent**`(v, GraphAdjacency{Dir, Types, GraphScan}, fn)`: out, then in; a loop once; undirected edges in every direction. `Degree`, `Vertex`, `Edge`, `VertexByKey`, `EdgeByKey`. Witness of an edge: ID with the root's commitment.
- **Changes**: `GraphDiff(a, b, scan, fn)` in bounded memory: what an adjacency follows. In a transaction `TransactionRoot.Graph` is the batch and `Indexes` the collections that follow; `made[i].reader(s)` with `gphReaderOf` reads the staged generation.
- **Relations**: `RelFrom{Kind: "graph", ID, Path: "vertices"|"edges"}`; conditions on _id, _from and _type bound what is read.
- **Files**: `Export` (text with SHA-256), `GraphLoad`, `GraphLines`, `GraphPairs`, `GraphMLSchema`, `GraphMLItems`; `graphAdmit` checks any root with a graph's note: a merge of graphs can publish through `recAdmit`.
- **Hooks in existing code**, all small: recFeatures, recordsCreateAs, recordsForkAs, RecordBatch.check, plain, fillRecords (from, next), recAdmit, recMergeOf, mergeRecords, the root of a collection in captureApply, TransactionRoot(ed), compose, recDid, idxTypedDef,
  Relation (open, keyRanges, scan.open), relRoot, relation's owner check, recordsOp, handleRecords, recordsErrorCode, owners' routes and ownRecords, discovery (`graphs`: 1), unknown features (two lists), the command.
- **Not done here**: source map lines and producer sums (the row is in testing-harnesses/z4/c1/srcmap.py); costs of the 13 new tests (seconds in raw/tests.txt). Merges of two graphs; GraphML out.

Nothing is pending in this slot.
