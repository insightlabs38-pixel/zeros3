# DF247 state

- Status: ACTIVE. Integrator/publisher of DF244-DF247 (DF244, DF245, DF246 contributors); sole final gate owner.
- Owner token: df247-7329fb63821c. Lease claimed 2027-01-01T02:04:22Z, renewed 2027-01-01T03:25:27Z, expires 2027-01-01T06:25:27Z.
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

## Integration, prepared on the peers' active heads (code/pending; not yet merged: waits for their READY)
- `integrate.py MINE R246 R245 R244 OUT` combines the four zeros3.go over the pin (own sections lifted, seven small conflicts by rule, one
  recApply over DF246's recPlan); `hooks.py OUT` attaches the compositions; `*.go.txt` are this slot's sections and tests on that tree.
- Built and passing there: typed source and index source of queries, format "typed" of indexes, transactions with typed, bring and indexes,
  typed merges, workspaces with collections and indexes, owners. Lab code/lab.py: 147 of 147 answers equal to SQLite, also elsewhere.
- Next: CLI test, in-process timing, planted defects, then at READY: merge, maps, producer sums, costs, freeze, fast, authority, publish.
