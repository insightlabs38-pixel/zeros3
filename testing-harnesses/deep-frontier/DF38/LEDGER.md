# DF38 ledger

## Pins (read at claim, 2026-12-04T22:57Z)
- research/next c5cf669 (DF37 close, DF37_PARTIAL; tested d168103a, engine sha256 24a0756a, production binary b4bb983f).
- main 2ac9cab (frozen, unchanged). audit/df-f7-f14 4e8644d (F19 close). audit/dot 45d33f9 (MA31 checkpoint).
- Go 1.27.0 (go.mod). Run token 5b595953c1243d889464bcd4632ace36; claim eccf102.

## Phase A receipts
- A1 F8 E2 on the DF37 binary (b4bb983f, rebuilt reproducibly from c5cf669): oracle ok=4 bad=2 (k000, k001),
  verify -deep FAILED (raw/a1_e2_fscopy_df37.txt). F8-002 = F18-006 = F19-011 reproduced at DF37.
- A1 F8-001 (eacces, nosidecar, magic) and F14-001 X3 (one, all; fresh process, no cache): collect refuses,
  0 deleted, 6/6 remote objects kept (raw/a1_f8001_f14001_df37.txt). First eacces run failed only because the
  binary sat in a 0700 directory; rerun from a world-readable path.
- Deletion paths in the engine: `remoteCollect` (CLI `remote collect` and `maintRemote`; the only payload DELETE),
  `abortStaleUploads` (multipart aborts, payload keys only), `upload` aborting its own failed multipart. No other
  route deletes, overwrites with other bytes (keys are content-addressed) or reuses a remote object.
- Docs: OPERATIONS.md recommended "bucket versioning or retention longer than your backup retention" — inaccurate
  for the engine (plain GET after a delete marker is 404; no versioned GET). Corrected in DF38.

## Dot (read-only, 45d33f9)
- Severity census: 1 HIGH (MA17-001, integrated in DF34), 4 MEDIUM (MA30-001/002 integrated DF36; MA29-001 deferred
  DF37, opt-in representations; MA30-007 unvalidated), 1 UNRATED hypothesis, 241 LOW performance. No CRITICAL and
  no finding against remote collection or backup invariants. Disposition: no Dot patch in DF38; handed to DF39.

## Decisions
- D1 Single serialized owner per repository; no distributed lock or lease (DESIGN §5-6).
- D2 Remote registry (one mutable object, conditional writes) + immutable root manifests; protection is per
  whole object key; bundles kept whole.
- D3 Unmanaged remote stores keep offload but lose collection until `remote manage -init` (fail closed).
- D4 Roots never expire; release is explicit. Grace stays crash hygiene only.
- D5 Legacy stores with payload get a collection hold unless the operator adopts copies or confirms none exist.
