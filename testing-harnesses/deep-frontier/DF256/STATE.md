# DF256 state

- Status: **DF256_READY**. Contributor slot 1 of DF256-DF259; DF259 integrates, qualifies and publishes. Not the final qualifier. Report: README.md.
- Owner token: df256-deec4e8a7fde. Lease claimed 2027-01-01T19:40:25Z, RELEASED 2027-01-01T21:00:50Z with this READY checkpoint; no renewal follows.
- Baseline pin: research/next f8d58d95c803363251259869a1a9f7b46f3cb175 (DF252_COMPLETE DF253_COMPLETE DF254_COMPLETE DF255_COMPLETE
  DF252_DF253_DF254_DF255_INTEGRATED, all leases released), engine blob 462a6a2a.
  Gates there (DF255 raw/gate.txt): fast PASS 343 s on 1e221a2f; authority first FAIL (fixture of TestDF228Partition), repaired, PASS in full 1399 s on 6a92534d, same engine blob.
- Predecessor slot DF252: DF252_READY b79cfe8c, released, integrated in the pin. No recovery needed.

## Candidate
- zeros3.go blob 2b4c83c5b2e2a115c9453fbdabd29e15bababf71 (sha256 c330bef9e8a7f648946173313b510d186d76a65ae1330d0a9804dd3cc79efb43), zeros3_df256_test.go blob 7fdae318cf9eeb7d95eb6b3035584dbeba5fac95,
  lab zeros3_df256_lab_test.go (tag df256lab). Nothing of DF256 is pending.
- Not run, by assignment: scripts/validate.sh in any form.

## Interfaces (section 16zz18; rules are its head comment)
- `Store.RelationOpen(RelFrom) (*Relation)`: holds a generation until Close. `Fields`, `Pin` (give it back and the rows are the same), `Rows` (a table's before deletes), `Unreadable`.
- `Relation.Scan(RelScanOptions) (RelOp)`. `RelOp`: `Fields`, `Next(ctx)` (nil: the end; lent until the next call), `Close`. Read columns by `b.Places()`, `RelCol.At`, `relForm(type)` and the slice of that form, `Bytes(r)`, `Value`.
- **DF257**: take `RelOp` as input; `RelRows(fields, rows, size)` is a source for tests. Keep `CopyTo` copies and charge `Held()`; dictionaries are shared and not in it. Numbers of two types are equal as `relCmpNum` says
  (exact, NaN = NaN, -0 = 0): hash by value, not by form. `newRelCompiler(fields).compile/condition` and `relNode.eval/filter` with a `relEval` for expressions over joined rows; `RelWhere`/`RelProject` over any operator.
  A joined row has no single `RelRow`: batches of other operators give their own. Order is by key or file; `Workers` does not change it. `relPlan.part` gives row groups one by one, if partial aggregates want them unordered.
- **DF258**: `RelStats` (parts, left out, pages, bytes, values) after Close; `Rows()`; `relPush` and `Relation.keyRanges` say what a condition bounds; `relNode.fails` says what must not be reordered: a conjunct may move before
  another only if neither can fail, or the error that ends an answer moves. `Facts`: "" known, make, statistics, none.
- **DF259**: `RelRequest`/`RelationRead` (tokens, limits), `RelOfText` (the conditions of `view -where`), `RelOfQuery` (16zz9's expressions). Literals without a type take the other operand's.

## At the merge
- Changed outside of the section: `selPlanner.deletes` (its loop over equality deletes is `selSource.equals`, unchanged), `selPlanner.known` and one line in `facts`, `recBatches` (now over `recBatchesIn`), `writeRecordsError` (seven rows),
  `ownerOps`, `ownRecords`, `recordsOp` (POST relation), `main` (relation). No format, journal record, store feature or root.
- Not regenerated: producer sums, test costs (seconds: raw/tests.txt), the source map, whose row would be: "Relations: typed batches over record collections, tables and Parquet files, expressions, scans (`zeros3 relation`, DF256)".
