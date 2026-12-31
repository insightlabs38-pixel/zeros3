# DF243 state

- Status: ACTIVE. Integrator/publisher of DF240-DF243 (DF240, DF241, DF242 contributors); sole gate owner. Last group of DF204-243.
- Owner token: df243-1d87f27bea12. Lease claimed 2026-12-31T22:02:17Z, renewed 22:42Z, expires 2027-01-01T01:42:00Z.
- Baseline pin: research/next 04a606878c3af11953cc58790b31e7f6a3842b97 (DF236_COMPLETE DF237_COMPLETE DF238_COMPLETE DF239_COMPLETE
  DF236_DF237_DF238_DF239_INTEGRATED, all leases released; FF from b811b52a). Tested source 50c87e6e. Gates there (DF239
  raw/gate.txt): fast PASS 194 s (after test-only fix of TestDF197Lifecycle on d33243ae), then authority PASS 974 s.
- Predecessor slot DF239: COMPLETE, released, published at the pin. No recovery needed.
- Next: read current source, DF204-242 reports and peers' STATE; select the compound application workflow slice.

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
