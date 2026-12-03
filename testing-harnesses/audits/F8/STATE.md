# F8 — Remote storage, durability and lifecycle · STATE

- State: **closed — COMPLETE** (2026-12-03T05:36Z)
- Run token: `92c7247e7380165e240a755d02025de9`
- Lease: released at close (last lease until 2026-12-03T06:12:24Z)
- Claimed: 2026-12-03T04:55:28Z
- Audit branch base: `6e2496619e7ff0a93f32c761176511223993fc01` (DF26 close: DF26_EFFECTIVE on research/next)
- Audited source (primary): `a477f50` (DF26 tested engine; no `*.go` change to 6e24966)
- main at claim: `2ac9caba60cc050a595cefef7b791aa718803c0e` (unchanged, not touched)

## Completed
- Read 00_CAMPAIGN_START.md and F8_REMOTE_LIFECYCLE.md in full; verified DF26 terminal close and report on origin/research/next.

- Source trace of section 13g (offload/recall/collect/status), retire-on-unlink, tier move of stubs, rebalance offload, DF26 recall/maintenance floor.
- F8-001 CRITICAL confirmed and published (README, FINDINGS.tsv, raw/e1_collect_failopen.txt).
- Harness: code/f8lib.sh, code/setup_offloaded.sh, code/gen_bodies.py (real binary a477f50 + zeros3 serve as remote, curl SigV4). Smoke: 12 objects offloaded, oracle ok=12.
- E2 (raw/e2_fscopy_backup.txt): documented stopped-store filesystem copy loses offloaded objects after the original's gc + collect -> F8-002 HIGH.
- E3 (raw/e3_faults.txt, code/faultproxy between engine and signed remote): lost PUT, corrupted read-back, 35% 503 storm, SIGKILL during upload/recall/collect. All acknowledged objects intact; nothing published on a bad upload; reruns converge. Killed recall leaves a pack-size `recall-*.tmp` that online maintenance never sweeps -> F8-003 LOW.

- F8-001 patch (patches/F8-001_collect_fail_closed.patch, manifest patches/README.md): `git apply --check` on a477f50 OK; regression test fails 3/3 unpatched, passes patched; DF22/DF23 remote + DF26 real-ENOSPC tests pass in a clean worktree; patched binary keeps 6/6 remote objects in E1.
- E4 (raw/e4_old_binary.txt): main 2ac9cab refuses the remotepack store on every opening command; store tree unchanged. No finding.
- E5 (raw/e5_economics.txt): offload transfer, stub footprint, disk-cache reuse (restart: 0 remote requests), churn through online maintenance -> F8-005 LOW; remote down / no credentials: offloaded GET 500 after 1.2 s / 0.01 s, hot PUT/GET and maintenance unaffected.
- E6 (raw/e6_bundle_dead.txt): dead bundle members -> F8-004 MEDIUM. E7 (raw/e7_sidecar_no_pack.txt) -> F8-006 LOW. E8 (raw/e8_remote_reinit.txt) -> F8-007 LOW.
- E9 (raw/e9_diskfull.txt): real ENOSPC on tmpfs during offload (feature write, stub write): nothing published, rerun completes. E10 (raw/e10_exclusivity.txt): offload/recall/collect/init refuse a served store.
- METHOD.md, REPRODUCE.md, README.md written; DF27 (research/next 3c4fc4f, ledger only) changes no engine code, so no newer revision to recheck.
- E11 (raw/e11_store_isolation.txt): two independent stores on one bucket and prefix stay isolated by StoreID keyRoot. Focused `-race` on the patch PASS (raw/p1_patch_race.txt). E1d (raw/e1_default_grace.txt): F8-001 reproduced at the default 15 min grace (magic and nosidecar).
- Source checks with no finding: upload/read-back/pack-id triple read (a bad upload read must repeat identically in two reads to pass read-back); disk cache files outside `.rpc`; abortStaleUploads ignores list pagination (converges over runs).

## Next
- None in F8. Left for development (not this audit): integrate the F8-001 patch, document F8-002 in docs/OPERATIONS.md, schedule F8-003..007 per FINDINGS.tsv df_destination.

## Decisions (owner away; recorded here)
- Owner runs F7 and F8 as separate parallel tasks; this run does F8 only and does not take another audit after F8.
- Verdict COMPLETE, not LIMITED: every F8 question has a reproduced or measured answer at a477f50; exclusions (full suite, full -race, real S3 providers, clock skew, real power loss/media) are listed as NOT RUN in METHOD.md and README.md and are outside what this VM can do without real infrastructure.
- a477f50 stays the audited source: research/next 3c4fc4f (DF27, ledger only) changes no engine code.
- F8-001 destination: first DF that touches remote collect (DF27 is maintenance scheduling); the patch is a proposal and was not applied to any development branch.

## Resources
- No spend or credit telemetry is visible in this session; none recorded. Wall time claim (04:55Z) to close (05:37Z) about 42 min on a VM shared with F7; longest single job was the 16 min default-grace wait (E1d).
