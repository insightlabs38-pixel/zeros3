# F16 state

- Batch: F16 Alternative storage-engine architectures
- State: **closed: LIMITED** (claimed 2026-12-03T21:57:50Z, closed 2026-12-03T23:34:09Z)
- Run token: c397eaba04755fa9912d4555523aac7d
- Audit branch tip at claim: baf3665 (F15 close: LIMITED)
- Predecessor: F15 closed LIMITED at baf3665 (terminal close verified on remote)
- Primary source pin: 89cf2f4 (DF29 close, DF29_EFFECTIVE); tested engine c30620a, zeros3.go blob 3aaf67c identical at both
- Development state at claim: research/next 2fc2942 (DF30 active, provisional, not a stable baseline)
- Main at claim: 2ac9caba60cc050a595cefef7b791aa718803c0e (unchanged)
- Launch context: launched alone by the owner's coordinator after F15 closed. Coordinator assignment: F16 only, no successor claim; owner away.

## Progress
- Dev corpora fetched with F15 pins (code/fetch_f16.py): ts-js 4 objects, npmA 2489, jsonA 567, rnd 1. Holdout not fetched (frozen in HOLDOUT.md first).
- Cost map, small-object families, DEFLATE hot packs after gc + repack + compact + gc (raw/cost-dev.jsonl):
  per-object metadata (manifest + framing + journal) is 32-37% of store bytes in the v1 lane and 28-32% in the opt-in binary lane; namespace open heap ~383 B/object.
- OT-1 object-table prototype (code/zeros3_f16_ot_test.go, tag f16ot): model test (6 seeds, flush/compact/reopen/cut), crash cuts at 6 boundaries x 6 operations, and damage refusal tests pass (code/zeros3_f16_otcheck_test.go).
- Matched small-object result (raw/ot-small.jsonl, raw/engine_cold*.txt|jsonl): per-object LZRC + 32 KiB run dictionary (the engine cold-pack codec model) gives 737,280 B (jsonA) and 3,211,264 B (npmA) vs engine cold 1,228,800 / 5,361,664 (v1) and 1,130,496 / 4,964,352 (binary lane), GET p50 within 15% of engine cold. Same-codec DEFLATE per object: -28% / -32% vs engine hot after maintenance.

- Large objects (ts-js, rnd): OT-1 equals the engine's CDC lane within noise; the engine's delta lane (F15) is far smaller for ts-js; OT-1 has no delta.
- Scale, synthetic 200,000 x ~1 KB (raw/cost-scale.jsonl, raw/ot-scale.jsonl): engine v1 299.3 MB after maintenance, open 401 ms, heap 352 B/object;
  OT-1 flate-perobj 152.9 MB, flate16k 108.0 MB (open 2.2 ms, heap 15 B/object, GET p50 98 us vs 23 us), lzrc-perobj-dict 92.2 MB (GET p50 33 us; LZRC flush/compaction 3-10x slower).
  PUT write bytes OT-1 1.14-1.20 GB vs engine 2.06 GB (single writer, one fsync per PUT on both).
- Churn harness (code/zeros3_f16_churn_test.go) trial at N=2000 passes on both systems (raw/churn-trial.jsonl).
- Frozen holdout (raw/holdout/, code/sumholdout.py): C1 PASS on H-npm (OT-1 lzrc-perobj-dict 12,877,824 vs engine cold v1 26,054,656, -50.6%; vs cold binary lane -45.7%; GET p50 0.93x), FAIL on H-json (a 15.8 MB bundle, D1: -7.4%);
  supplementary H-json2 PASS (-24.9% / -20.8%, GET 0.98x). C2 PASS H-npm (-41.6%), FAIL H-json (-2.3%), H-json2 PASS (-20.2%). C3 PASS (H-ver -2.6%).
  C4 FAIL (64 KiB blocks save 11-17% more but GET p50 4.4-35x). C5 PASS (every GET SHA-256 matched, every store verified).
- Churn N=20000 (raw/churn.jsonl): after prune engine 35.4 MB (journal 18.3 MB, raw/churn-engine-breakdown.txt), OT-1 8.9 MB (no history kept);
  ingest device writes engine 10.2 / 3.7 KB per PUT (1 / 16 writers), OT-1 5.2 / 2.6 KB; wall equal at 16 writers.
- OT-1b direct records (code change after the holdout; model seeds 6-7 and damage test value-direct pass). Post-holdout runs (code/run_post.sh) in progress:
  OT-1b, history archive cost (61-70 B/mutation), SQLite control (318-970 B/object overhead).
  200K synthetic OT-1b lzrc-direct-dict: 83.1 MB (vs 92.2 MB per-object index, engine 299.3 MB), open 2.2 ms, heap 5.2 B/object, GET p50 34 us.
- Post-holdout runs complete (raw/post/): OT-1b -1.4 to -4.6% on dev/holdout, -9.8% at 200K; H-npm with OT-1 history kept -47.0% vs engine cold;
  SQLite 200K 180.4 MB (258 B/object overhead, 3.2 GB device writes); churn with history kept: OT-1 10.8 MB, OT-1b 8.8 MB vs engine 35.4 MB.
- H-ver engine lanes (raw/hver/): cold cdc 700,416, cold def-archive 307,200 vs OT-1 663,552 (delta wins, as expected).
- FINDINGS.tsv/.jsonl generated (code/mkfindings.py): F16-001..F16-009, no CRITICAL/HIGH.
- 10^6 synthetic (raw/scale1m/): engine 1,672 MB vs OT-1b 719.9 MB at byte-identical DEFLATE payload (16 KiB blocks 540.1 MB, GET 99 us);
  open 476 vs 6.5 ms; heap 68 vs 4.9 B/object; LIST 0.31 vs 1.15 s. It exposed a reconciliation error: the engine pages its namespace
  (B3 generations, overlay floor 2^18 rows). Corrected: RECONCILIATION.md note, F16-003 retracted (DISPROVEN), F16-I018 withdrawn,
  new F16-010 (open re-hashes the covered journal prefix, PROBABLE) and F16-I021; DECISIONS stage 1 rewritten.
- Deliverables final: README, RECONCILIATION (with correction), METHOD, REPRODUCE, ARCHITECTURES, HOLDOUT, DECISIONS, FINDINGS (10), IDEAS (21), code/, raw/, MANIFEST.tsv.

## Decisions (owner away)
- Baseline 89cf2f4 (latest closed DF batch); DF30 is provisional and not used.
- Main radical prototype: unified object table (one keyspace, WAL, immutable runs with inline small bodies, separated CDC chunks for large objects). Chosen because metadata, not payload coding, dominates the measured small-object store after F15.
- External controls: SQLite via the Python standard library (no install). Nothing installed.
- Verdict LIMITED (not COMPLETE): substrate-level timings only, process cuts not power loss, compatible engine step modeled not built, remote-first screened only, OT-1b post-holdout only.
- Spend telemetry is not available in this session; no cost figure is estimated.
- No writes to research/next or main (main 2ac9caba60cc050a595cefef7b791aa718803c0e unchanged; research/next advanced by DF30 sessions, not by F16). Root test suite not run: no engine patch.

## Next step
None for F16. Handoffs: DECISIONS.md section 8 (F17, F18). F17 not claimed or started (coordinator assignment: F16 only).
