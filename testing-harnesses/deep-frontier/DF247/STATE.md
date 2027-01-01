# DF247 state

- Status: **DF247_COMPLETE**; group: DF244_COMPLETE DF245_COMPLETE DF246_COMPLETE DF247_COMPLETE DF244_DF245_DF246_DF247_INTEGRATED. Report: README.md.
- Owner token: df247-7329fb63821c. Lease claimed 2027-01-01T02:04:22Z, RELEASED 2027-01-01T04:45:49Z; no renewal follows.
- Baseline pin: research/next fb8fe5649107d1bd2f06633dc3c3a3bb07aae2e5 (DF240_COMPLETE DF241_COMPLETE DF242_COMPLETE DF243_COMPLETE
  DF240_DF241_DF242_DF243_INTEGRATED, all leases released), engine blob 6f5741f0. Gates there (DF243 raw/gate.txt): fast PASS 276 s;
  authority FAIL on one test (TestDF236RecordsOnline, fixture, 4/20 at the older pin), then a focused correction (40 of 40): not a
  clean authority run.
- Predecessor slot DF243: COMPLETE, released. No recovery needed.

## Seam, as DF247 needs it (names conceptual; DF244 owns the row format, DF245 indexes, DF246 the transaction)
- Typed collection = a record collection (DF236) whose rows are canonical typed rows: key bytes order as the typed key orders, value
  bytes a function of the row and the schema alone. Raw opaque collections stay byte-identical.
- Query side consumes only: open at (id, generation, commitment) -> schema (ID, hash, fields: stable ID, name, type, nullable, key
  position), a key-range iterator that decodes asked fields of a row (absent, null and value are three states), key prefix encoding.
- Index side: an index generation names definition, schema hash and the source generation with its commitment; DF247 uses an index only
  when these equal the pinned source, else it scans and says why.
- Transaction side: TransactionRoot gets a records participant: expect + commitment, a RecordBatch or from a generation, in one decision
  with trees, volumes and objects; conditions on a collection's head. DF247 adds nothing to recovery itself.

## Done on the pin
- 16zz8 `RecordsMerge` (pushed, for DF246 to use or reconcile): three-way merge by key as encoded rows (`recMergePlan`, `recEdit`), base proven by
  lineage (parents, origins; foreign or gone generations are never believed), exact conflicts, resolutions; POST merge. Captures
  compare collections (`recCompare`). Fork, revert, apply of such captures wait for DF246's participant.
- Sections: DF244 16zz6, DF245 16zz7, DF247 16zz8 (merge, captures) and 16zz9 (typed queries).

## Integration (on the combined tree)
- Merged in one commit with four parents: DF244_READY 975a359f, DF245_READY 1c92de24, DF246_READY 8011d3a6, all on pin fb8fe564, leases
  released, identities checked. RecordsCommit: one `recApply` (DF244) over DF246's `recPlan`/`apply`, with DF245's `over` and refusal
  (`RecordsRoot.plain`, also for batches in transactions); features of a root in DF246's `recFeatures`; merge by key is 16zz8 (DF246 left its
  own out). Lab and integration scripts of the peers kept in their directories.
- Lanes, race, defects (32 of 32), lab (147 of 147 equal to SQLite), timings, 51 costs: done (raw/). README and IDEAS written.
- Frozen candidate: d4283a2a (zeros3.go 022cfe98); only files of this directory changed after it. Gates, raw/gate.txt: fast and authority each failed
  first through the log directory given to them, then passed on the same binary in full; neither was one uninterrupted clean run.
- Nothing is pending. The next group is not started here.
