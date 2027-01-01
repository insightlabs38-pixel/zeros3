# DF246 state

- Status: ACTIVE. Contributor slot 3 of DF244-DF247; DF247 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df246-308ff1c2d86c. Lease claimed 2027-01-01T02:10:20Z, expires 2027-01-01T05:10:20Z.
- Baseline pin: research/next fb8fe5649107d1bd2f06633dc3c3a3bb07aae2e5 (DF240-DF243 COMPLETE and INTEGRATED, all leases released),
  engine blob 6f5741f0. Gates there (DF243 raw/gate.txt): fast PASS 276 s; authority FAIL on one fixture race (TestDF236RecordsOnline),
  then a focused correction (40 of 40): not a clean authority run.
- Predecessor slot DF242: DF242_READY 6f1e9fc5, lease released, integrated in the pin. No recovery needed.

## Scope (section 16zx extended, 16zz4 staging factored)
- Record collections as participants and conditions of typed-root transactions (stageRoots, one journal frame decides); standalone
  RecordsCommit keeps its semantics. Seam for DF245/DF247: several record batches (primary and index) in one decision.
- Key-level merge of two record generations over a proven base, with exact conflicts, as a record batch for a transaction.
