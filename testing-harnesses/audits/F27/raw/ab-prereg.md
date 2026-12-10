# F27 publication-path A/B: pre-registration (frozen before any A/B run)
Written 2026-12-10T14:52Z and pushed in commit a7f2e300 (15:00Z), before the first A/B run (15:08Z). No A/B data existed when
these rules were written. (The first draft of this line gave a wrong freeze time, 15:20Z; corrected at 15:10Z, rules unchanged.)
A driver smoke test (20 PUTs of 4 KiB, txn and split, not part of the A/B and not used) ran between 14:53Z and 15:00Z; it exposed
the stats accounting bug fixed by P3.
Engine: research/next 097a411a (zeros3.go 971ed414), one production binary, plain `go build`, go1.27.5.
Driver: F22 iobench (audit/df-f7-f14, testing-harnesses/audits/F22/code/iobench, unchanged), device vda.
Arms (same binary, only the environment differs):
- split: default (J1 journal, segments, compact/binary journal, ZMF2, seal)
- txn: ZEROS3_PUBLICATION=txn (DF56 publication units)
- j2: ZEROS3_JOURNAL_FORMAT=j2 (grouped journal)
- loose: ZEROS3_SMALL_OBJECT_STORAGE=off (no segments; one CAS file per record)
Cohorts:
- c1: authentic files, first 1200 regular files <=256 KiB under go1.27.5 GOROOT/src (LC_ALL=C sort), conc 1
- c16: same files, conc 16
- v4: 150 keys x 4 versions, 4096 B text, edit 0.05, delete 0.3, conc 4, seed 2701
- big: 20 x 2 MiB random, conc 4, seed 2702 (control)
Reps: 3, arm order rotated per rep, fresh store per run, medians of 3.
Metrics (iobench): device bytes written per op (put + syncfs drain), device writes per op, p50, p99, put wall.
Extra (F27): store footprint (du -sb) after the run; `zeros3 stats` on the stopped store.
Rules:
- T1 (replication of DF56): txn device bytes/op <= 0.85 x split on c1 and c16.
- D1 (domination): an arm is called dominated by split only if, in every cohort, its median device bytes/op >= split's,
  its median device writes/op >= split's and its median p50 >= 0.97 x split's. Otherwise it is a distinct regime and
  the report names the cohort and metric where it wins.
- Wall clock is reported, not gated. A single run is not a result.
