# DF246 state

- Status: ACTIVE. Contributor slot 3 of DF244-DF247; DF247 integrates, qualifies and publishes. Not the final qualifier.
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

## Interface (in zeros3.go on this branch; stable)
- `TransactionRoot{Records: id, Create | Expect, Commitment, From: &TransactionFrom{}, Batch: []RecordOp, Note: JSON string}`. Number is head+1,
  always one generation. Expect may be 0 with a batch or next alone: whichever head the lock finds; results have the number.
- `TransactionRoot.next func(head *RecordsReader, made []TransactionRooted, sink *volSink) (*RecordsRoot, error)` for code that makes the generation
  itself: typed batch (DF244), index (DF245), merge (DF247: `recMergePlan.store` fits). Called after all roots without next/last are staged, in
  request order, so an index root placed after its primary sees `made[i]`: number, commitment, and content by `made[i].reader(s)` before it
  has a name. Returned content, counts and origin count; ID, generation, parent, time are set by the caller; Note if the request has none.
- Conditions: `TransactionCondition{Records, Generation, Commitment}` (head), or `{Records, Check: []RecordOp checks}` and/or
  `{Records, Since, Ranges, Commitment}`: only these keys, or nothing in these key ranges changed after generation Since.
- `recPlan(tree, ops)`, `recPlan.apply(s, sink, root)`, `RecordsRoot.succeed(note)`, `RecordsRoot.as(identity)`, `recSeeker.row(key)` (ascending keys
  without reading what lies between): reuse them in typed batches, so fields that are added to RecordsRoot travel along.
- A conflict of a collection's head is errRecordsConflict (not errVolumeConflict): retry loops in 16zj* need both.
- Taken: store feature `recordstxn` (removed by journal unseal), row kind 3, transaction API version 3, `POST records/revert`.

## Next
1. Tests: independent model, cuts by SIGKILL, recovery, conditions beside writers, HTTP/owners/receipts. 2. Lab. 3. Defects, report, READY.
