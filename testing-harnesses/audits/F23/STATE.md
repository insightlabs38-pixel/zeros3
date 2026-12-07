# F23 state

Status: ACTIVE (checkpoint 2026-12-07T10:00:51Z). Run token e69c90d5a0ed027b3138ce7c35e68960. Lease-until 2026-12-07T10:45:51Z.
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

Pending runs: holdout confirmation per HOLDOUT.md (code/conf.sh code/conf.plan, running since 09:51Z);
then link calibration (code/calib.sh), a delta-dependency read lane, final tests and patch checks.
