# F7 state

- Audit: F7 — Content integrity, cache trust and representation authority
- State: active (checkpoint 1)
- Run token: fcbfa12325de7be975630fef56d72c17
- Lease until: 2026-12-03T05:53:00Z (45 min; renew every 10–15 min)
- Audit branch base: 6e2496619e7ff0a93f32c761176511223993fc01 (DF26 close: DF26_EFFECTIVE on research/next)
- Primary source pin: 6e24966 (zeros3.go identical to DF26 tested engine a477f50; later DF26 commits are report-only)
- Branch created by this run from DF26 close (no audit/df-f7-f14 existed on origin at 2026-12-03T04:55Z).

## Decisions (owner away; recorded here)

- Coordinator assigned this execution F7 only; F8 runs in a separate task. This run will not claim another audit.
- DF26 is closed (6e24966), so the DF26 gate is satisfied; no polling needed.

## Completed

- Claim (05:55Z push 3364168).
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

## Next

- Plan-cache keys/settled partitions vs retention and dependencies; decoded-window cache (B9) and remote page cache
  under rot; alternate copies/missing record/retirement variants of B; feature-floor ordering; deliverables.
