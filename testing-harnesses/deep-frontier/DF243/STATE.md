# DF243 state

- Status: COMPLETE. DF240_COMPLETE DF241_COMPLETE DF242_COMPLETE DF243_COMPLETE DF240_DF241_DF242_DF243_INTEGRATED. Integrator/publisher
  of DF240-DF243; sole gate owner. Last group of DF204-243: no further group. Published to research/next by fast-forward. Report: README.md.
- Owner token: df243-1d87f27bea12. Lease claimed 2026-12-31T22:02:17Z, RELEASED at publication 2027-01-01; renewal stopped.
- Baseline pin: research/next 04a606878c3af11953cc58790b31e7f6a3842b97 (DF236_COMPLETE DF237_COMPLETE DF238_COMPLETE DF239_COMPLETE
  DF236_DF237_DF238_DF239_INTEGRATED, all leases released; FF from b811b52a). Tested source 50c87e6e. Gates there (DF239
  raw/gate.txt): fast PASS 194 s (after test-only fix of TestDF197Lifecycle on d33243ae), then authority PASS 974 s.
- Predecessor slot DF239: COMPLETE, released, published at the pin. No recovery needed.

## Selection (own slice, on the pin)
- Cost map (source and a probe on the pin, /tmp probe p1): an application's state across objects, trees, volumes and record
  collections (DF236) can be captured at one instant (DF239), but it cannot leave the store as one independent closure:
  `archive create -all` silently leaves every record collection out (the probe's archive held the tree only); `capture archive`
  refuses a series with a records member; an owner with collections cannot `export -all` and its archive proof refuses (ownApart).
  So recovery plans (DF235), media sets (DF234), protection files and Python-only readers never see the collections.
- Compared: (a) record collections as archive roots (section 15n): native root and nodes as records, values as content, a
  catalog that a Python reader understands, import with IDs and commitments; then captures, owners and recovery go through it;
  (b) record collections as participants of typed-root transactions (16zx), so captures revert/apply and workspaces take them;
  (c) only a composed test over what exists (no gap closed). Selected (a): it is the gap that breaks independent recovery of
  the workflow (silent loss in -all), it is contained in one format with feature fencing, and (b) needs the records lock
  inside the rootTxn writer protocol (left, recorded as a limit). DF240-DF242 scopes: physical I/O, operations, consumers.
- Invariant: an archive that names a collection's generation restores exactly that root (commitment), every record's bytes,
  and lineage; `-all` holds every generation of every collection; older readers refuse such archives by feature "records".
- Compound workflow (TestDF243Workflow): one owner's scientific collection (objects, a data tree, a record index naming files
  by commitment), captured, archived with its capture, protected, restored into an independent store, verified record for record;
  a hostile control (random values) and an unsupported case (capture revert of a records series, refused by name).

## Own slice: done on the pin (commits 4e688d50..553b67c0)
- Archives (15n): kind "records" roots (archRecordsRoot 6, feature "records"), catalog "records"/"rec"/"gone" lines (values as
  text "v", base64 "data" or rows "x"), base-relative generations, bundle view of collections (bundleView.recs by commitment),
  import with IDs and commitments (archiveMissing continues heads), `-records ID[@GEN|@all]`, `-all` takes every generation,
  zs3archive.py ls/cat/extract/verify. Captures: `capture archive` holds a records member; restore from the archive gives
  NAME.records. Owners: ownArchive names collection generations, export -all below a prefix holds them (and refuses another
  owner's by `records=`), ownIn proves them; OwnerReport.apart removed. Recovery plans count collections by generation.
  `archive import -endpoint`: each collection as one export file into the server's records import (restoreCollections).
- Tests: TestDF243ArchiveRecords, TestDF243Workflow; TestDF239Compose's owner block now asserts the new contract.
  raw/tests.txt (lanes), raw/defects.txt (10 of 10 planted defects caught), raw/lab.txt + lab.jsonl (pin, Restic 0.18.1).
- Next: wait for DF240/DF241/DF242 READY (poll 5 min); merge; interaction checks (DF241 lifecycle of generations vs captures
  and archives holding collections; DF240 core lending in archive export with records; DF242 tables in the workflow); maps,
  producer sums, costs; fast then authority; publish.

## Integration (2027-01-01)
- Merged: DF240_READY 57ad3602 (82ba57dc), DF242_READY 6f1e9fc5 (9eb165d7), DF241_READY e8f3b049 (source map conflict resolved).
- Interaction tests added: online=offline archive under the lender; TestDF243Lifecycle (DF241 rules + captures + archives + recovery);
  DF242 table with deletes in TestDF243Workflow. Producer sums, source map, 22 costs. Next: freeze, fast, then authority, publish.
- Gates (raw/gate.txt): fast PASS 276 s on 49efc6e8; authority FAIL 1265 s (TestDF236RecordsOnline, pin-known 4/20), fixture
  corrected, 40/40 and both lanes pass alone. Remaining unmet obligation: none of the assignment; the authority gate is not a clean run
  (disclosed). Architectural limits in README (collections in transactions and in the root transfer protocol).
