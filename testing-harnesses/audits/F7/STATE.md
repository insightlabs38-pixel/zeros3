# F7 state

- Audit: F7 — Content integrity, cache trust and representation authority
- State: **closed — COMPLETE** (F7-002 MEDIUM, F7-003 LOW, F7-001 DISPROVEN; no CRITICAL/HIGH)
- Run token: fcbfa12325de7be975630fef56d72c17
- Lease: released at close (last active lease 2026-12-03T06:06:21Z)
- Audit branch base: 6e2496619e7ff0a93f32c761176511223993fc01 (DF26 close: DF26_EFFECTIVE on research/next)
- Primary source pin: 6e24966 (zeros3.go identical to DF26 tested engine a477f50; later DF26 commits are report-only)
- Branch created by this run from DF26 close (no audit/df-f7-f14 existed on origin at 2026-12-03T04:55Z).

## Decisions (owner away; recorded here)

- Coordinator assigned this execution F7 only; F8 runs in a separate task. This run will not claim another audit.
- DF26 is closed (6e24966), so the DF26 gate is satisfied; no polling needed.

## Completed

- Claim (04:55Z push 3364168); checkpoint 1 (05:08Z push b1c8af6).
- B: DF24 same-process rot reproduced at 6e24966 (`code/zeros3_f7_rot_test.go`, `raw/rot_sameprocess.jsonl`).
  DF24's own test still fails with DF24_ROT_SAMEPROCESS=1 ("published a delta on a rotten base"), but the end-to-end
  outcome is benign: 10/10 contents read exactly after apply, reopen and reclaim; fresh scan-context proofs of the two
  records on the rotten base pass; the rotten base itself was re-encoded from verified cached bytes (proof checks its
  SHA-256), so the rot was healed and verify is clean. Control (chunk cache off): base fails, verify reports 1 issue.
- Trust trace so far: every authority proof uses newAuthScanCtx (store chunk cache nil) and checks the whole-content
  SHA-256; CLI `authority` sets ZEROS3_CHUNK_CACHE_MIB=0 unless set; AuthorityOptimize has no server caller.
  DF23 partial reads: block SHA-256 from a read index bound by SHA-256 in the local sidecar; remote tables never
  trusted; dictionaries SHA-checked; page cache CRC + record verification; recall re-verifies the pack id.
  Fingerprint-run locator compares full digests. Pack staging decodes every record with checks before publish.
- C: residual (xd3) ranged exec vs whole vs independent reference: 4,800 ranges equal; bounded fuzz 120 s clean
  (`code/zeros3_f7_resid_test.go`, `raw/resid_fuzz.txt`).

- C feature floors: **F7-002 MEDIUM CONFIRMED** (reproduced with a fault hook). `authRecordFeatures` derives the
  delta fences from `casRead(rec.Pieces[0].SHA)` and treats a read error as "no fence"; a transient read failure
  between the closure check and the feature step published a version-3 record while FORMAT.json lacked `xd3`, and a
  fault-free retry did not raise it (only `zeros3 authority features -apply` would). No wrong bytes: older decoders
  reject version 3 (DF24 source), so a downgraded build would open the store and fail those reads instead of refusing.
  Candidate patch `patches/F7-002-feature-header-fail-closed.patch` (fail closed, header read across pieces):
  reproducer passes, focused regressions pass (`raw/regress_F7-002.txt`). packlzrc/remotepack fences: source trace
  shows them raised before pack publication (publishCheckedPack); not fault-injected.
- C signed ranges: real binary, SigV4 curl, 12 objects after `authority optimize -apply -archive` (6 version-3
  residual deltas, 2 version-1, 4 pins): 2,133 ranges exact with the chunk cache on and 2,133 with it off; verify OK
  (`code/http_ranges.sh`, `raw/http_ranges.txt`).
- Plan cache: cached options are re-encoded and proved before publication; settled-partition signatures bind the
  executable, policy, node flags, options and component placement, and a settled skip only leaves proven records in
  place (no integrity path). Window cache (B9): opt-in, ranged reads of gzip/zstd/zip/exe representations only,
  keyed by representation digest, CRC per window, never used by whole reads or proofs (source trace).

- B receipts: DF24's own test re-run at the pin (`raw/df24_rot_test.txt`): FAIL with DF24_ROT_SAMEPROCESS=1, PASS
  with the chunk cache off, PASS in a fresh process.
- Existing DF21/DF23 integrity tests re-run at the pin and bounded DF23 fuzz (`raw/df21_df23_receipts.txt`).
- Deliverables: README.md, FINDINGS.tsv, METHOD.md, REPRODUCE.md, raw/, code/, patches/ (with MANIFEST.md).

## Close

- Verdict COMPLETE: trust chain and principal scenarios have dispositions (README "Limits" lists what was traced
  but not fault-injected). Full suite NOT RUN; race NOT RUN. Closure authorizes no fix.
- This execution does not claim another audit (coordinator assignment: F7 only).
