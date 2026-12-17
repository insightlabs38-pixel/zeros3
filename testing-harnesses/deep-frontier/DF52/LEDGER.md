# DF52 ledger

## Pins
- Source: research/next e4958a4f (DF51 close, DF51_PARTIAL); engine zeros3.go sha256 prefix e240c249
- Frozen main 2ac9caba (untouched). Toolchain go1.27.0.
- Run token: 33d47aec237ae28fd0839ab6c5939025 (claimed 2026-12-08T00:26:22Z, lease 45 min)

## Milestones
- 2026-12-08T00:26:22Z claim (lease until 2026-12-08T01:11:22Z)
- 2026-12-08T00:29:36Z Phase A: synth 10k x 1 KiB after maint 8.45 MB, framing 1.92 MB (22.7%); heartbeat (lease until 2026-12-08T01:14:36Z)
- 2026-12-08T00:37:43Z heartbeat: pack format 2 (16 B record header) implementation in progress (lease until 2026-12-08T01:22:43Z)
- 2026-12-08T00:50:29Z checkpoint: pack format 2 native (engine 5932a586), fast PASS; full suite discovery next (lease until 2026-12-08T01:35:29Z)
- 2026-12-08T01:12:44Z checkpoint: explicit per-store admission (new stores, repack -pack-format 2), estimates, migration crash matrix (15 SIGKILL cuts), remote stub format; engine b79f37c7 (lease until 2026-12-08T01:57:44Z)
- 2026-12-08T01:18:43Z mutants 9/10 killed, M7 survivor killed by a new test; h52 holdout running (lease until 2026-12-08T02:03:43Z)
- 2026-12-08T01:27:08Z h52 R1-R7 PASS (raw/h52/rules.txt); final qualification on engine b79f37c7 next (lease until 2026-12-08T02:12:08Z)

## Decisions
- D52-D1 adopt pack format 2 (16 B record header, index unchanged). Alternatives: header without any anchor
  (12 B; loses cheap wrong-mapping detection and lost-record naming), index without digest (open would read
  every record header), index v3 (locator generation and stub formats; deferred D52-I1).
- D52-D2 fence at store creation + explicit `repack -pack-format 2`. Original hypothesis (lazy fence at the
  first format 2 publication, as DF40) rejected by discovery run 1: G1 TestAuthorityEquivMaintenanceKeepsFormat.
- D52-D3 old-binary tests keep their premise via ZEROS3_PACK_FORMAT=1 in df40LegacyForms and TestDF40Compat,
  TestB9OldBinaryRefuses (same mechanism as their DF40 pins); TestDF52OldBuildRefuses covers format 2.
- D52-D4 layout-premise test updates: FB07 header offsets, P1A header byte positions, DirectPack spec bytes
  (now both formats), PhysicalAccounting framing per pack, DF18 run harness pack format (df52PackV2).
- D52-D5 producer table regenerated (DF45/DF50 guard); source maps renumbered.

## Evidence
- Discovery runs (scratch, not qualification): root 2307 -> 11 fail + 1 unexpected skip on 5932a586, triaged above.
- Dev d1 (raw/dev): synth 10k x 1 KiB alloc after maint 0.941, cold 0.935; D52-enc 0.996, D52-doc 0.988.
- h52 (raw/h52/rules.txt): R1-R7 PASS. Fuzz FuzzDF52PackLayout 47k execs (dev run). Mutants raw/mutants*.txt.
- TestDF52MigrationCrashMatrix: 15 real SIGKILL cuts (fence, record written, before/after sync, validated,
  before publish, after rename, published, before source delete x2, deleted, repack done), all recover.
- 2026-12-08T01:37:48Z fast PASS on b79f37c7; root-qualify running (lease until 2026-12-08T02:22:48Z)
- 2026-12-08T01:38:36Z root-qualify strict PASS on b79f37c7: 2315 = 2067 pass + 248 policy skip, +8 DF52 tests, none removed, no status change (raw/qual; test binary 1520d319, production 24176c15); costs and baseline refreshed; authority running (lease until 2026-12-08T02:23:36Z)
- 2026-12-08T01:49:03Z heartbeat (authority running) (lease until 2026-12-08T02:34:03Z)
- 2026-12-08T02:02:00Z authority attempt 1 (test binary 1520d319, raw/authority-attempt1): native 109 + 11 PASS; hook 1955 + 237 + 3 fail:
  TestDF52MigrationMixedPacks / CrashMatrix (fixture counts CDC packs; under the hook fewer packs exist) -> classified
  g1CDCSpecific "layout" + G1 ledger rule (D52-D6); TestFB03_ConcurrentSinksLinearizable = DF40-DF49 hook flake,
  reproduced base 6/20, cand 3/20 under ZEROS3_G1_RETIRE_ALL, 0/10 normal (raw/fb03), ack prepared. Test binary
  changed, so root-qualify and authority rerun on the new identity (lease until 2026-12-08T02:47:00Z)
- 2026-12-08T02:12:29Z root-qualify attempt 2 (test binary c43e3da9): 2066 + 248 + 1 fail, TestOrdinaryOpenUsesNamespaceCheckpoint (DF46 flake signature; 0/40 base and cand, raw/nsflake); resume with ack after authority (lease until 2026-12-08T02:57:29Z)
- 2026-12-08T02:16:19Z container restart killed authority attempt 2 (no receipt); resuming root-qualify with ack, then authority again (lease until 2026-12-08T03:01:19Z)
- 2026-12-08T02:35:22Z root-qualify resume PASS (c43e3da9): 2315 = 2067 + 248 with the acknowledged namespace flake; authority running (lease until 2026-12-08T03:20:22Z)
- 2026-12-08T02:41:40Z authority PASS on b79f37c7 / test binary c43e3da9 without acknowledgement (FB03 passed): hook 1958 + 237,
  native 109 + 11; G1 ledger exit 0 (316 CDC-specific tests, 36 invariants; raw/authority/g1-ledger.txt).
  Baseline refreshed from raw/qual (+8 DF52 tests, none removed, no status change); costs refreshed. (lease until 2026-12-08T03:26:40Z)
- 2026-12-08T02:48:38Z targeted race 134 selected: 128 pass + 6 skip, 0 races (raw/race); fuzz FuzzDF52PackLayout 149k execs
  (raw/fuzz.txt); static PASS (raw/static.txt: reproducible 452bb165, stdlib only, 16 commits by
  insightlabs38-pixel, 0 trailers).

## Close
- Verdict DF52_PARTIAL: pack format 2 adopted (D52-D1..D6), h52 R1-R7 PASS, all mandatory gates PASS on engine
  b79f37c7 / test binary c43e3da9. Unresolved: inline manifests, journal facts, index v3, format 2 segments.
- Lease released at close (2026-12-08T02:48:38Z). Successor not launched; main and audit refs untouched.
