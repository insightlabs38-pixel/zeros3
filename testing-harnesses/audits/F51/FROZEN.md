# F51 frozen plan (written before any held-out input was fetched)

Pin research/next d1a28c22c (tested tree 5eca37281, engine blob ca04c184). Candidate = pin + F51 patches
(owner accounting `stats -by-owner [-owners FILE]`; owner-fair upload admission, `serve -owners FILE`).
Lab-only arm "cap": candidate plus a share cap (an owner at or above ceil(slots/owners present) waits);
built from the candidate with a lab-only edit, never part of a patch.

Dev (used to build everything): libuv two overlapping windows (team-a SKIPNEWEST=300 LAST=300, team-b LAST=450,
10 versions each), zlib (team-c, 10 versions), synthetic fairness mix (16 MiB x32 vs 4 KiB x4).

Held-out (fetched after this file is pushed; never used for development):
- histories (gen_hist.py, 8 versions each): redis branch 7.2 LAST=300 (team-r), valkey HEAD LAST=300 (team-v,
  a fork of redis: authentic cross-owner sharing), curl HEAD LAST=300 (team-c), jq HEAD LAST=300 (team-j).
- churn timeline (churn.sh): A=team-r, B=team-v, C=team-c, D mirrors A's newest tree.
- retirement and isolation (retire.sh): tenants r, v, c, j; retire team-v; snapshot of team-r after version 3.
- fairness (fair.sh, SYNTHETIC bodies, unsigned payload): ingest 4 MiB x24, build 256 KiB x8, meta 1 KiB x2,
  20 s; arms pin, cand, cap interleaved, 3 rounds; medians reported, every round kept.

Hypotheses and scoring (fixed now):
- H1 exact accounting: on the held-out shared store, retiring team-v frees live chunk bytes equal to its
  exclusive column (exact), and the amortized columns sum to the live totals (exact).
- H2 stability: owners that did not act in a churn step see 0 change in logical and standalone charges; the
  related owner (A) sees >= 5% change in amortized or exclusive in at least one step caused by B or D.
- H3 gap of the current baseline: per-bucket stats `scope_unique_chunk_bytes` (current objects only) is
  <= 0.5x the owner's standalone chunk bytes for team-r and team-c after step 1.
- H4 isolation: settled separate stores (r, v, c, j) total >= 1.1x the settled shared store's
  actual_store_file_bytes; between unrelated owners (c, j vs r, v) shared chunk bytes are <= 1% of standalone.
- H5 retirement: after retiring team-v, gc plus the default repack frees < 50% of what a full repack frees,
  and the full repack reads >= 5x the bytes it frees.
- H6 fair admission: cand vs pin, median over rounds, meta and build ops/s >= 2x, ingest MB/s >= 0.9x.
- H7 share cap: cap vs cand, median, meta and build ops/s >= 1.2x with ingest MB/s >= 0.95x. Adopt only if H7 passes.
- Cost: `stats -by-owner` wall time <= 1.5x one per-bucket `stats -bucket` on the same store.

## Addendum (written after the held-out runs, before the inputs below were fetched)
The owner-grouped repack (`repack -owner-groups`, patch 0003 of the final series) came from a post hoc look at the
held-out retirement (settled packs mix every owner). It was built and tuned on dev (libuv, zlib) and the held-out
store only, so it gets one fresh check on inputs fetched after this addendum is pushed:
- histories (gen_hist.py, 8 versions, LAST=300): lua/lua (team-l), tmux/tmux (team-t), facebook/zstd (team-z),
  interleaved, snapshot of team-l after version 3, settled with `repack -apply -recompress` and gc.
- arms (retire_groups.sh, final candidate binary): cur (as settled) and owner (one `repack -apply -max-live-percent
  100 -recompress -owner-groups`, then -owner-groups on every later repack); retire team-t.
- H8: in the owner arm gc alone frees >= 50% of what the cur arm frees in gc + default repack + full repack, and the
  owner arm's final actual_store_file_bytes is <= 1.05x the cur arm's. The relayout's cost is reported, not scored.
