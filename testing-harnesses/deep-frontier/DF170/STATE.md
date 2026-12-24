# DF170 state

- Status: DF170_READY. Contributor slot 3 of DF168-DF171 (integrator DF171).
- Owner token: df170-c679a63d0279. Lease RELEASED 2026-12-24T12:43:14Z; renewal stopped.
- Baseline pin: research/next d1a28c22cf0b015fd092b84dac042dd77a237f44 (DF164_COMPLETE DF165_COMPLETE DF166_COMPLETE DF167_COMPLETE
  DF164_DF165_DF166_DF167_INTEGRATED, all leases released), engine blob ca04c184dc20f8353691dccc71b1bb361f26540d.
- Predecessor slot DF166: READY, released, integrated at the pin. No recovery was needed.
- Candidate: commit 8f8f0eaf49d2272f39ef60f1a8ec9d1084d3f7db; zeros3.go 01c710f3c530f1af04eec3e760f842c2a0d6f408, zeros3_df170_test.go ef41b03e9f704fc780fd034467c650a8b91fac30.
  Also changed: zeros3_df49_test.go and zeros3_df82_test.go (oracles), docs/ARCHITECTURE.md. The commit after it holds only this file.
- Evidence on that engine: raw/tests.txt, raw/tables.md (its last table is an earlier engine, and says so), raw/final.jsonl.gz.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite. Source map, producer stamp and test costs are stale until DF171 regenerates them.
- Taken: no format, feature, flag, command or section number. Report fields graph_list_reads and graph_snapshots_kept.
- Remaining obligations: none. Handoff notes: README.md, "Validity and fallback" and "Tests and hand-off".
