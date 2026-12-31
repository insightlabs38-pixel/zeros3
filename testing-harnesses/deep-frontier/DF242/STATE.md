# DF242 state

- Status: ACTIVE (claimed). Contributor slot 3 of group DF240-DF243; DF243 integrates, qualifies and publishes.
- Owner token: df242-a2e3bea9a947. Lease claimed 2026-12-31T22:04Z, renewed 2026-12-31T23:35Z, expires 2027-01-01T01:05Z (renewed by checkpoint commits).
- Baseline pin: research/next 04a606878c3af11953cc58790b31e7f6a3842b97 (DF236_COMPLETE DF237_COMPLETE DF238_COMPLETE DF239_COMPLETE
  DF236_DF237_DF238_DF239_INTEGRATED, all leases released). Tested source 50c87e6e, engine blob 3f1561c4; DF239 raw/gate.txt:
  fast PASS 194 s, authority PASS 974 s on 50c87e6e.
- Predecessor slot DF238: DF238_READY 7a99bb83, released, integrated in the pin. No recovery needed.
- Supplementary (owner, for DF242): native Iceberg delete files as a candidate gap (DF212 refuses them, DF215 carries them,
  DF213 selections cannot apply them); otherwise only contained interoperability defects of the chosen work.
- Cost map (pin, measured with Spark 3.5.7 / Iceberg 1.10.0 and pyiceberg 0.12 on loopback): every Spark request to the catalog was
  refused (its signer puts the body digest in base64; a namespace of two levels is signed with the path encoded twice); with that
  fixed, Spark DELETE, UPDATE and MERGE in merge-on-read are refused (400), copy-on-write rewrites every touched file; tables with
  delete files cannot be imported, planned, forked or selected; a catalog expiry of n snapshots expires one.
- Compared: (a) Iceberg row-level deletes, format 2 (position and equality files), through the whole table path: real writers
  (Spark SQL, Iceberg's Java API), readers (Spark, pyiceberg), plans, import, forks, check, selections; (b) a restic REST backend
  (no client here, a new protocol with no store data model behind it); (c) NBD over TCP (DF160 already has structured replies and
  block status; a transport only). Selected (a): a real consumer gap, named by the owner, with independent clients available.
- Scope: section 16zz2 (tables) gains delete manifests, proof of position deletes against the branch's data files, plans that name
  the deletes of each data file (Iceberg's sequence and partition rules), deep check, import and forks that write position deletes
  anew for new addresses; section 16ze2 (selections) leaves deleted rows out by writing kept row groups anew; the catalog takes delete
  files and writers' data sequence numbers. Invariant: no reader of the store's table, plan or selection sees a deleted row, and no
  live row is missing. Seams for DF243: TableAddDelete, TableDataFile.Deletes, TableSelected rows_deleted; no store feature, format,
  root kind or journal record is new. Nonoverlap: DF240 hardware/I/O, DF241 operations; no shared function changed with them.
- Done so far (research/df242): engine and tests; Spark DELETE/UPDATE/MERGE, compaction and expire_snapshots through the catalog;
  selections equal to Spark with position and equality deletes; OWID corpus, 3 rounds (raw/lab_owid.jsonl); fuzz target; docs.
  Planted defects: a first pass missed five scan-rule defects (masked by each other: references and bounds); TestDF242Rules was
  added for them. Next: defects again, receipts, README, READY.
