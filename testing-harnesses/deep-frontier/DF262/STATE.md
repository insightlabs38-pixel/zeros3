# DF262 state

- Status: **DF262_READY**. Contributor slot 3 of DF260-DF263; DF263 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df262-cc961e478fed. Lease claimed 2027-01-01T23:03:39Z, RELEASED 2027-01-02T00:18:57Z with this READY checkpoint; no renewal follows.
- Baseline pin: research/next 9f0f38aced86379b42679a17ed013d0561de3b79 (DF256_COMPLETE DF257_COMPLETE DF258_COMPLETE DF259_COMPLETE
  DF256_DF257_DF258_DF259_INTEGRATED, all leases released), engine blob d73fae9053e9de0fa35dbe0f09625b228c1411e1.
  Gates there (DF259 raw/gate.txt): fast PASS 245 s, authority PASS 1312 s in full on 9f60d09c, after a first fast run that failed one test (TestDF229Interrupted, repaired there).
- Predecessor slot DF258: DF258_READY d84ad576, released, integrated in the pin. No recovery needed.

## Selected scope (section 16zz24, `zeros3 traverse`, POST records/traverse; 16zz22, 16zz23, 16zz25 are left to DF260, DF261, DF263)
- reach, path (by edges or by cost, one or all), walks of patterns; exact witnesses; one or both ends; budgets; relational operators (TraverseReach, TraverseExpand).
- Seam TraverseSource, with an own adapter over typed collections (keys, index), other relations in memory.

## Candidate
- zeros3.go blob 7eba317b12afe070ab05625660b51157a7522a58 (sha256 e519baa5065e43d051dd24b0cc4c4780bbce44f2e46d9adb42b97717524915de), zeros3_df262_test.go blob b33545b0cb342701d653e1b0eb3d983a17318240, testdata/df262 (made by code/golden.py);
  lab zeros3_df262_lab_test.go (tag df262lab; code/prep.py makes its graphs, code/judge.py asks NetworkX).
- Evidence: raw/tests.txt (with seconds of the new tests), raw/defects.txt, raw/lab.txt, raw/judged.txt; all on this blob. Nothing is pending.
- Not run, by assignment: scripts/validate.sh in any form. Producer sums and the source map are not regenerated; the map's row:
  ("Traversals: what edges reach, shortest paths with exact witnesses, walks of patterns (`zeros3 traverse`, DF262)", "// 16zz24. ")

## At the merge (section 16zz24 stands before "17. Lifecycle", where the peers' sections do: keep all, in order)
- Changes elsewhere, a line or few each: owner's operations (two lists), error table of records, handleRecords, main's commands. ftCursor gained a method, forward, in this section.
- No name of this section (trv*, Traverse*) is one of DF260's, DF261's or DF263's as they were pushed on 2027-01-02T00:05Z.
- **The seam is `TraverseSource`**: numbers (uint32) for vertices, `Edges(in, fields, labels)` giving a reader that takes a list of vertices and emits batches (a RelBatch, From, To, ID of an edge as bytes), in any order;
  `Vertices` and `EdgeValues` for properties; `Access` says whether a side is cheap (anything but "load"): then paths go from both ends. `TraverseOn` answers a request on any such graph. trvIDs numbers byte strings.
  `Need` is optional. check_weights knows only this section's own adapter, trvRecords, and refuses others.
- For 16zz22: a GraphReader as a source: vertex ID = its number in order-preserving bytes, edge fields = label and properties; VertexID() is one int64 or uint64 field.
- For 16zz23: an AdjReader that answers for the generation replaces `trvKeyed`: choose it in trvRecords.access before the indexes; labels are a hint only, steps are judged again here.
- For 16zz25: `TraverseReach` (a RelOp of vertex, depth, cost) and `TraverseExpand` (rows joined with edges of one step). Path witnesses go by `TraverseOn`, as JSON; the IDs of edges in it are keys of the edge collection.
  The model of the tests (df262Model, df262Check) takes another form of graph by a case in df262Put.
