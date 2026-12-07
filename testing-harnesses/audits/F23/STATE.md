# F23 state

Status: CLOSED COMPLETE (2026-12-07T11:30:16Z). Run token e69c90d5a0ed027b3138ce7c35e68960. Lease released.
Audit branch audit/df-f7-f14, directory testing-harnesses/audits/F23 only. No writes to research/next,
main or audit/dot; no PRs.
Parent: F22 close ed606ae96b738886c11876fad71e91198fee261b (COMPLETE).

Source pin: DF48 close 3ab035dd3ea4498716bac3b1bdce51359120dfa5 (latest closed DF batch at claim),
zeros3.go sha256 2c18b77d45148dcc95ff3a7a5575c85df0c8bb224b739b3a9a48f72df64cc87d. DF49 active on
research/next (41bd40c9 at claim); main 2ac9caba unchanged. Go 1.27.0 auto-downloaded at 08:59Z (host 1.24.7).

Progress:
- Facility: code/netproxy (shared-link shaping, per-request JSONL, faults), code/loadgen (own SigV4,
  exact readback), real `zeros3 serve` as endpoint; loopback scratch keys generated per run.
- Dev lifecycle screen (raw/screen-dev): recall and restore -mode local issue 1,379 serial 32 KiB GETs
  (121 s at 80 ms/100 Mbit). P1 scan windows: recall 6.7 s, restore 7.5 s, 7 GETs, exact.
- verify -deep (raw/verify-dev): 1,133 GETs, 1.88x bytes (header pass re-reads 40 MB uncached; chunk
  pass one GET per chunk). P1 forward header stream + P2 deep lookahead prefetch: 31.4 s -> 8.7 s at
  80 ms, 24 GETs, 1.0x of whole-pack bytes per pass; verdict unchanged. Tests incl. faults PASS.
- Foreground (raw/fg-dev): cold sparse 4 KiB reads cost one RTT (p50 87 ms at 80 ms); with working set
  over cache and 2 bulk readers, sparse p99 99 -> 196 ms (shared fan-out + link).
- Replication (raw/repl-dev): protocol3 within 1.16x of link floor; no-op rerun 1 request with
  -namespace-projection; one dropped stream window aborts the batch: 2.0x wall, +35% bytes; kill -9
  leaves nothing visible, resume reuses delivered chunks.
- Offload: serial per pack (upload, HEAD, full readback, index GET): 11.3 s vs ~4.5 s duplex floor.

- P3 (opt-in pipelined offload, ahead=1): 11.3 -> 7.8 s at 80 ms, same bytes; crash/endpoint tests PASS.
- HOLDOUT.md frozen at 395250ea before the holdout set existed; holdout set built after (raw/holdout-manifest.jsonl).
- Race test of F23 (P1+P2) and DF22 remote tests: PASS (raw/tests/race-f23-df22.txt).
- Drafts: RECONCILIATION.md, IDEAS.md, code/mkmap.py (NETWORK_MAP), code/calib.sh (link calibration).

- Holdout confirmation COMPLETE (10:28Z): 117 lanes, 91 with independent read-back + verify, all exact.
  Frozen rules R0-R4 PASS at r80 (3 rotated reps + A/A): recall 15.7x, restore 13.6x, verify -deep 3.40x,
  tier move 1.30x, scrub 1.40x, offload 1.16x, backup/foreground unchanged; bytes <= 1.068x; RSS within +35 MiB.
  raw/holdout/RESULTS.tsv (code/conf_eval.py), receipts raw/holdout/conf/, traces raw/trace/*.jsonl.gz.
- Patches split (P1, P2, P3, tests); each applies alone and in sequence to 3ab035dd and to 5212a605.

- Link calibration COMPLETE (10:30Z, raw/calib/CALIBRATION.tsv): r80 one 32 MiB GET 76.7 Mbit/s,
  4 concurrent 96.9 Mbit/s, PUT 87.5 Mbit/s, 20 small GETs p50 82.6 ms; all probes exact.
- Dependency lane COMPLETE (raw/dl, code/dl.sh): history version of an ELF and a tar, cold and remote,
  read at r80 after `authority optimize` (archive and default profiles) vs no optimize. No delta: worst
  whole read 0.37 s, 5 requests, depth 1. Default profile (one local delta): 4.85 s, depth 56; archive
  profile (2 deltas): 9.22 s, 175 requests, depth 104; 4 KiB reads p99 97 -> 269/707 ms; the current
  (base) version also regresses 0.43 -> 2.60 s (depth 30). All reads exact; CAND unchanged. Run 0
  (no /usr/bin/time, optimize skipped) kept as raw/dl/run0-no-delta.
- serve ignores ?versionId on GET/HEAD/DELETE (raw/compat/versionid.txt, code/vid.sh): DELETE naming a
  historical version removed the current object (204); DeleteObjects and copy-source refuse versionId.
- Remote-state faults COMPLETE (raw/holdout/faults2): no credentials, missing object, corrupted object;
  INC and CAND fail closed (rc 1, victim stays a stub), verify -deep flags it, rerun after repair exact.

- Engine tests on the patched pin (raw/tests): targeted F23/DF22/DF31 15 PASS; race flagged the P3
  crash test (test hook global shared with the in-process endpoint), test fixed, race PASS; vet and
  gofmt clean; validate.sh fast first FAILED on the source map (patch shifted line numbers), fixed by
  F23-P4-source-map.diff (code/tocfix.py), then PASS (312 s).

- Deliverables COMPLETE: README, RECONCILIATION, METHOD, HOLDOUT, REPRODUCE, FINDINGS (16), DECISIONS,
  CRITICAL_PATH, NETWORK_MAP.tsv, TRANSFER_ECONOMICS.tsv, HANDOFF (15), IDEAS (I001-I014),
  patches/ (P1-P4, tests, MANIFEST), raw/ receipts and traces, code/ harness.

Close: COMPLETE. No CRITICAL or HIGH findings. MEDIUM: F23-001, F23-002, F23-013, F23-014.
NOT RUN: root-qualify, authority, authority-race, fuzz, milestone multi-lane, t1run race, builds on
5212a605; real providers, TLS, WAN loss. Infra stopped; scratch outside the repo only.
Next audit: F24 (HANDOFF.tsv rows for F24, starting with H13 and H01).
