# F16 state

- Batch: F16 Alternative storage-engine architectures
- State: **active** (claimed 2026-12-03T21:57:50Z)
- Run token: c397eaba04755fa9912d4555523aac7d
- Lease-until: 2026-12-03T22:57:40Z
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
- Experimental object-table engine OT-1 (code/zeros3_f16_ot_test.go, build tag f16ot) written, not yet compiled or tested.

## Decisions (owner away)
- Baseline 89cf2f4 (latest closed DF batch); DF30 is provisional and not used.
- Main radical prototype: unified object table (one keyspace, WAL, immutable runs with inline small bodies, separated CDC chunks for large objects). Chosen because metadata, not payload coding, dominates the measured small-object store after F15.
- External controls: none installed yet.

## Next step
Compile and test OT-1, write RECONCILIATION.md and HOLDOUT.md, then matched comparisons.
