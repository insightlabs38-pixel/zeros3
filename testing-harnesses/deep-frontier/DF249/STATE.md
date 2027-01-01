# DF249 state

- Status: **DF249_READY**. Contributor slot 2 of DF248-DF251; DF251 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df249-f1cd1b446335. Lease claimed 2027-01-01T07:09:57Z, RELEASED 2027-01-01T08:56:37Z; no renewal follows.
- Baseline pin: research/next 9df15d5785cf8b538df4eba2d986efd1df62c1fb (DF244_COMPLETE DF245_COMPLETE DF246_COMPLETE DF247_COMPLETE
  DF244_DF245_DF246_DF247_INTEGRATED, all leases released), engine blob 022cfe98.
  Gates there (DF247 raw/gate.txt): fast and authority PASS on the frozen binary, each after a first run that failed through its log directory.
- Predecessor slot DF245: DF245_READY 1c92de24, released, integrated in the pin. No recovery needed.
- Section 16zz11 and the seam as DF251 proposed.

## Done (report: README.md; format: head comment of section 16zz11)
- Candidate: zeros3.go blob 2e3ca5e9, zeros3_df249_test.go blob f696b900. raw/: lab, before, proto, tests, defects. Nothing is pending in this assignment.
- Not run here, by assignment: fast, authority, broad suites. Test costs for the registry: raw/tests.txt. Producer sums are not refreshed; source map row added.

## For DF251 (it has tried blob 0a26213d..d2488eb0 of this branch; changed since)
- **Reading rows**: `annPlan.vector(src, key, raw)` is now `rd, err := p.open(src)`, one for each goroutine and use, then `rd.vector(key, raw)` and `rd.each(fn)`. Your
  `typed()` belongs in `annRows.open` (let `TypedVector` pass beside `TypedBinary`) and in `annRows.vector`, which gives the field's `TypedValue.B`; no lock is needed.
  A float64 element that becomes a float32 is off by 2^-24 of it: `annGraph.least` has 10^-6 of the length for such things.
- **Search** reads candidates nearest first and passes over those that `least` shows to be too far, 10-25 rows instead of 64 or more. `measured()` asks for all at once: ask in
  blocks of k and stop in the same way.
- `annPlanOf(def, source, gen)` completes definitions (your order of check and idxTypedDef is there). `annTidy` became `idxTidyBy(id, 1, annNoteParse)`; `AnnPrune(id)` is new.
- **Transactions**: `annFollow(head, to, source)` only extends the tail, up to 8 times what a refresh bears; the next `AnnRefresh` links or builds although the index is current.
  So maintenance should refresh indexes that transactions carry. It refuses (`errAnnStale`, nothing committed) where a build is due.
- `AnnRefresh(id, {Source: stage})` binds to the stage; afterwards the index answers by contents for the generation published from it. `AnnSetReport`/`Report` is your table.
- Vector indexes are no members that `followIndexes` takes along, and `mergeRecords` leaves them: they refuse until refreshed.

## For DF250
- `AnnReader`: `Nodes, Entries, Links, Tuples (keys without the part byte, and which are live), Node, Measure` (estimates in the metric's units; never exact). Entries include the tail.
