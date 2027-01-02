# DF266 state

- Status: **DF266_READY**. Contributor slot 3 of DF264-DF267; DF267 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df266-20b4c3936143. Lease claimed 2027-01-02T04:29:32Z, RELEASED 2027-01-02T05:39:35Z with this READY checkpoint; no renewal follows.
- Baseline pin: research/next df9687830115e23c66b70d36935ec02c67afbb3a (DF260_COMPLETE DF261_COMPLETE DF262_COMPLETE DF263_COMPLETE DF260_DF261_DF262_DF263_INTEGRATED, all leases released),
  engine blob 0aea3e26d79dfd120d5dcc56eddc52635883f081. Gates there (DF263 raw/gate.txt): fast first FAIL (a shallow clone, four tests of old builds), then PASS; authority PASS 1094 s, on fe85335d.
- Predecessor slot DF262: DF262_READY 95a668da, released, integrated in the pin. No recovery needed.

## Selected scope (section 16zz28, `zeros3 graph temporal`; 16zz26, 16zz27, 16zz29 are left to DF264, DF265, DF267)
Valid time is two properties of DF260's vertices and edges, [from, to) in UTC microseconds or integers, null or missing: no bound. Generations stay what they are: what was known, when.
1. Events of elements with revisions: any order, repeats, corrections, retractions; the greatest revision counts. Policies for edges outside of their ends' time and for overlapping parallel edges.
2. Index of intervals (relational interval tree: two rows a piece) as a derived collection bound to contents: edges at an instant, in a window, and what begins or ends between two instants.
3. Results kept for (generation, instant): degrees, triangles, components of the simple graph, with the multiplicities they need; brought on by signed differences over generations and over time, or made anew; equal contents by either way.
Baseline: full scan and full recomputation. Invariant: an incremental result has the digest of one made anew. Independent: code/oracle.py (NetworkX, replay of events).

## Candidate
- zeros3.go blob 6afbdf96c01eec2a8a8b82ef3659ef41e0912546 (sha256 058c28fcbe86857a13b9236b1f972b3a42ce2d6a16e097fff6c929c56205d47b), zeros3_df266_test.go blob 0c4603b0edb771491947a141bc28ced6778f3258;
  lab zeros3_df266_lab_test.go (tag df266lab; code/trace.py makes its traces, code/oracle.py judges its answers). Nothing is pending.
- Evidence: raw/tests.txt (seconds of the new tests for the registry), raw/defects.txt, raw/lab.txt, raw/judge.txt; the lab's engine differs by comments and one refusal, as it says.
- Not run, by assignment: scripts/validate.sh in any form. Not regenerated: source map, producer sums, test costs. The map's row:
  ("Graphs in time: events by revision, an interval index, results at an instant brought on by differences (`zeros3 graph temporal`, DF266)", "// 16zz28. ")

## Interfaces (section 16zz28; its rules are its head comment). Names begin with tgr or Temporal
- **A graph at an instant** is (commitment of the generation, rule, instant). `Store.TemporalEdges(ctx, g, &TemporalQuery{At, Bare: true}, index, fn)` gives its edges in the canonical order (from, type, to, ID), lent, by an index or a scan: the
  sorted stream that DF264's matrices and DF265's joins take, with the edge's ID and g's commitment as witness. `After` goes on from a place. Conditions on the two properties say the same in GRAPH_TABLE and traversals, but for clipping.
- **Descriptor of a result**: `TemporalBinding` {graph, generation, commitment, contents, at, state}, in the root's note after "zeros3.temporal/1 "; `TemporalFor(id, root, at)` opens the generation that answers, by contents, or errTemporalStale
  (an errIndexStale). `Vertex`, `Vertices`, `Sums`, `TemporalDiff`. Another maintained measure: a field of tgrDef, its numbers in vertexRow, in tgrWhole, and in tgrGo.settle where a pair comes or goes.
- `TemporalApply`, `TemporalRefresh` (takes the derived collection's lock only), `TemporalSeries`, `TemporalVerify`, `TemporalCheck`, `TemporalHistory`, `GraphKnown(id, time)`.

## At the merge
- Changed outside of the section, a line or few each: `idxDerived` (one more note), `recordsOp` (" graph/temporal/" before " graph/"), `runGraph` ("temporal" before graphLife), graphLifeUsage (a line). Owners' operations are added by the section's init.
- No store feature, root, journal record, route prefix or dependency. Hook "temporal-refresh". Tests use df260Schema, df260Text, df260Err, df260Loose, df145Serve, df231Owner, df231At.
- Graph archives (DF263) bring indexes that answer; they do not know these collections yet: `records export` carries them.
