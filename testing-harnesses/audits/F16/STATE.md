# F16 state

- Batch: F16 Alternative storage-engine architectures
- State: **active** (claimed 2026-12-03T21:57:50Z)
- Run token: c397eaba04755fa9912d4555523aac7d
- Lease-until: 2026-12-03T23:11:56Z
- Audit branch tip at claim: baf3665 (F15 close: LIMITED)
- Predecessor: F15 closed LIMITED at baf3665 (terminal close verified on remote)
- Primary source pin: 89cf2f4 (DF29 close, DF29_EFFECTIVE); tested engine c30620a, zeros3.go blob 3aaf67c identical at both
- Development state at claim: research/next 2fc2942 (DF30 active, provisional, not a stable baseline)
- Main at claim: 2ac9caba60cc050a595cefef7b791aa718803c0e (unchanged)
- Launch context: launched alone by the owner's coordinator after F15 closed. Coordinator assignment: F16 only, no successor claim; owner away.

## Progress
- Dev corpora fetched with F15 pins (code/fetch_f16.py): ts-js 4 objects, npmA 2489, jsonA 567, rnd 1. Holdout not fetched (frozen in HOLDOUT.md first).
- Cost map, small-object families, DEFLATE hot packs after gc + repack + compact + gc (raw/cost-small-v1-bin.jsonl):
  per-object metadata (manifest + framing + journal) is 32-37% of store bytes in the v1 lane and 28-32% in the opt-in binary lane; namespace open heap ~383 B/object.
- OT-1 object-table prototype (code/zeros3_f16_ot_test.go, tag f16ot): model test (6 seeds, flush/compact/reopen/cut), crash cuts at 6 boundaries x 6 operations, and damage refusal tests pass (code/zeros3_f16_otcheck_test.go).
- Matched small-object result (raw/ot-small.jsonl, raw/engine_cold*.txt|jsonl): per-object LZRC + 32 KiB run dictionary (the engine cold-pack codec model) gives 737,280 B (jsonA) and 3,211,264 B (npmA) vs engine cold 1,228,800 / 5,361,664 (v1) and 1,130,496 / 4,964,352 (binary lane), GET p50 within 15% of engine cold. Same-codec DEFLATE per object: -28% / -32% vs engine hot after maintenance.

## Decisions (owner away)
- Baseline 89cf2f4 (latest closed DF batch); DF30 is provisional and not used.
- Main radical prototype: unified object table (one keyspace, WAL, immutable runs with inline small bodies, separated CDC chunks for large objects). Chosen because metadata, not payload coding, dominates the measured small-object store after F15.
- External controls: none installed yet.

## Next step
Large-object (ts-js, rnd) runs in progress; then metadata scale (synthetic 200K), churn, RECONCILIATION.md and HOLDOUT.md before any holdout fetch.
