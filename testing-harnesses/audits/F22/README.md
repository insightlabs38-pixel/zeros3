# F22: local I/O architecture and persistence efficiency

Verdict: COMPLETE. Source pin DF48 close `3ab035dd` (`zeros3.go` 2c18b77d…), audit branch only.

**Answer.** Yes, but the large part needs a format change. At one writer a 1 KiB PUT costs 19.5 KB of
block-layer writes and 2.0 flushes; about 9 KB of that is ext4 journalling caused by two growing files,
each fsynced (F22-001). Without a format change, presizing the active segment (P1) cut bytes per PUT by
12.9% on an unseen holdout with flushes unchanged and zero mismatches; it failed the frozen latency rule
(F22-002), so it is DEEPEN, not an integration candidate. One durable step per group (records and
visibility in one checksummed append-only file) is bounded at -50% bytes and -50% flushes for 1 KiB
objects in a calibrated out-of-engine control (F22-003): a DF52 input, not implemented.

**Holdout (frozen in HOLDOUT.md before data; 1,698 unseen files).** H1 PASS (B/A bytes per PUT 0.871),
H2 PASS (C/A 0.9996), H3 PASS (16 writers 0.944), H4 PASS (flushes 1.000), H5 FAIL (p50 0.975 vs 0.846 ms;
C, which runs A's code path, measured 0.986), H6 PASS (zero mismatches in 36 verifications), H7 PASS
(control within 9.4% of the engine). Exploratory lanes after the holdout show no P1 slowdown (B 0.757 vs
A 0.793 ms over 8,000 PUTs x5), which does not change the frozen outcome.

**Other findings.** Range reads hash whole chunks: 19.5x read per byte at 4 KiB ranges (F22-004).
Small GETs open the segment per request and repack opens the source pack per live record (F22-005/006,
DF49 recheck). Ranged GETs re-read the manifest each time (F22-007). Every open replays the whole journal
and re-hashes the active segment (F22-009, to F24). Verification re-reads are deliberate (F22-008).
No CRITICAL or HIGH finding: no correctness or durability defect was found.

**Patches.** `patches/F22-P1-presized-segments.diff` (engine), `F22-P1-tests.diff` (7 tests incl. a
24-kill real-process test), `F22-P1-test-model-p1c.diff` (one adapted test, owner review). `git apply
--check` passes on 3ab035dd and on DF49's active tip 41bd40c9. Tests: 193-test selection PASS with presize
on and off, race selection PASS, vet PASS.

**NOT RUN.** Full root suite, root-qualify, authority lanes, fuzz; power-loss replay (privileged);
slow-flush emulation (model only, BARRIERS.md); online maintenance interference and network lanes (F23);
open/replay at scale (F24); separate process-cold vs OS-cold tiny GETs.

**Handoff.** F23: I/O overlap of online seal/gc/repack, staging vs network, group size vs arrival rate,
slow flush. F24: publication cuts per barrier including P1's zero-tail recovery, power-loss replay,
resource failures (fallocate ENOSPC, 32 MiB per open store), open/replay at scale, the churn read anomaly.
See HANDOFF.tsv.

| File | Contents |
|---|---|
| STATE.md, RECONCILIATION.md | lease, pin, earlier findings and the cost map |
| IO_MAP.tsv, AMPLIFICATION.tsv | per-path I/O map; per-lane amplification with counter provenance |
| BARRIERS.md | happens-before graph, crash states, control, one-barrier designs, slow-flush model |
| HOLDOUT.md, DECISIONS.md | frozen rules; dispositions and gap to production |
| FINDINGS.tsv/.jsonl, IDEAS.md, HANDOFF.tsv/.jsonl | F22-001..014, F22-I001..I016, F22-H01..H13 |
| METHOD.md, REPRODUCE.md, MANIFEST.tsv | counters and windows; commands; file digests |
| code/, raw/, patches/ | harness, receipts, candidate patch |
