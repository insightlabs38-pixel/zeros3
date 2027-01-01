# DF246 state

- Status: @STATUS@
- Owner token: df246-308ff1c2d86c. Lease claimed 2027-01-01T02:10:20Z, expires 2027-01-01T05:10:20Z.
- Baseline pin: research/next fb8fe5649107d1bd2f06633dc3c3a3bb07aae2e5 (DF240-DF243 COMPLETE and INTEGRATED, all leases released),
  engine blob 6f5741f0. Gates there (DF243 raw/gate.txt): fast PASS 276 s; authority FAIL on one fixture race (TestDF236RecordsOnline),
  then a focused correction (40 of 40): not a clean authority run.
- Predecessor slot DF242: DF242_READY 6f1e9fc5, lease released, integrated in the pin. No recovery needed.

## Selection
- Compared: (a) a coordinator of its own for record batches (two-phase over recLock and the record renames): a second decision and recovery
  beside the journal's; (b) a row per record generation in the journal for every commit: standalone batches would pay the namespace's
  queue; (c) records as participants of DF204's rootTxn: one journal frame decides, the intent has the root's bytes, recovery as it is.
  Taken: (c). The collection's writer is recLock (not vols.mu), held from staging to the end; conditions take no writer.
- Dropped from my scope: key-level merge with proven base. DF247 wrote it on the pin (bff58876, RecordsMerge, lineage by origins); I supply
  the seam that stages it, not a second one. Captures, workspaces (16zj*) are DF247's, too; I do not touch them.
- Found in the cost map: RecordsCommit read every row between the least and the greatest key of a batch. Now it seeks.

## Interface (zeros3.go 16zx, 16zz4)
- `TransactionRoot{Records: id, Create | Expect, Commitment, From, Batch: []RecordOp, Note: JSON string}`. Number is head+1, always one generation.
  Expect may be 0 with a batch, next or lastBatch: whichever head the lock finds; results have the number.
- `next func(head *RecordsReader, made []TransactionRooted, sink *volSink) (*RecordsRoot, error)`: the whole content by code, for a typed batch (DF244), an
  index (DF245), a merge (DF247: `recMergePlan.store` fits). Called after all roots without next/lastBatch/last, in request order; `made[i]` has number,
  commitment and, by `made[i].reader(s)`, the content before it has a name. Of the returned root content, counts, origin and (if the request
  has none) Note count; ID, generation, parent and time are the caller's. `lastBatch` gives only a batch, then; it cannot give a Note.
- Conditions: `TransactionCondition{Records, Generation, Commitment}` (head), or `{Records, Check}` and/or `{Records, Since, Ranges, Commitment}`.
- `recPlan(tree, ops)`, `recPlan.apply(s, sink, root)`, `RecordsRoot.succeed(note)`, `.as(identity)`, `recSeeker.row(key)` (ascending keys).
- A conflict of a collection's head is errRecordsConflict (not errVolumeConflict): the retry loops in 16zj* need both.
- Taken: store feature `recordstxn` (removed by journal unseal), row kind 3, transaction API version 3, `POST records/revert`.

## For DF247, at the merge (RecordsCommit conflicts with DF244 and DF245; all three made sparse batches seek: keep one)
1. REQUIRED: a plain `Batch` in a transaction must be refused where RecordsCommit refuses it, or it would bypass the schema or the index: in
   `fillRecords`, before `recPlan`, test `next.Schema > 0` (errRecordsTyped) and `idxNoteParse` of the head's note (errIndexRecords), unless it came from
   lastBatch. Also From between opaque and typed collections, if DF244's rule (typed from the first generation or never) is to hold.
2. DF244's `recApply(rd, b, typed)` = `recPlan(head.tree)`, `head.succeed(note)`, `apply`, then Schema, SchemaHash, Rows. Its feature goes into
   `recFeatures`, which recPublish and fillRecords call. The struct copies in succeed and as carry its fields.
3. DF245's `b.over`: `recPlan(over.tree)` and `over.as(head.succeed(note))`. The binding in the Note needs `next`, not lastBatch. From drops the
   note, so an index that went back is none until it is refreshed.
4. Literals of bundleRoot have a seventh field, rec. Captures' revert, fork and apply of collections: From, Create+From, next.
