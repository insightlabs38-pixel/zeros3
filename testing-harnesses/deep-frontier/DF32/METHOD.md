# DF32 method

**Question.** How much of a cold first-pass `authority optimize` is necessary work, and how much of the rest can be
removed or overlapped without changing the plan, the stored bytes or any read?

**Host.** One 4 vCPU / 15 GiB Linux amd64 container, ext4 on virtio, Go 1.27.0 (go.mod). Measurements run one at a
time; no compile or test runs during a timed lane (one exception is recorded in `raw/runs.jsonl` notes). The page
cache is not dropped (no privilege): "cold" means an empty plan cache in a fresh copy of the fixture, not cold OS
pages. Wall time, child user+sys CPU and max RSS come from `getrusage(RUSAGE_CHILDREN)` around the CLI process.

**Fixture (dev panel).** The DF28 signed-S3 workload, rebuilt from the pinned DF20 inputs (`DF20/fetch.py`, every wire
and object SHA-256 matched) through DF28 `s3lane.py`'s workload, server and client (`ingest.py`): 5 families x 8
releases (TypeScript JS, grep tar, mime JSON, caniuse JSON, sed tar), 8 npm .tgz, 16 x 1 MiB random, 256 x 4 KiB
small; 320 objects, 346.4 MB logical, 335.7 MB allocated after ingest (DF28: 335.7 MB). The ingested store is copied
afresh for every lane (`lane.py`).

**Lanes.** `lane.py BINARY FIXTURE WORK LABEL OUT -- args`: one `authority optimize` at CLI defaults (mixed profile,
region discovery, localities 0/32/256, 4 candidates, depth 2), plan only or `-apply`; with `DF32_VERIFY=1` also
`verify -deep`. The row records the plan digest (SHA-256 of the ordered change list), planned bytes, the report's
phase seconds, encodes, allocation with and without `plan-cache/`.

**Rules fixed before tuning.**
1. An exact (E-lane) change must give the identical plan digest, planned bytes and published records on every lane,
   and the differential tests (`zeros3_df32_test.go`) must show identical option graphs (`df24Sig`), encode and
   verification counts, work accounting and plan-cache use at 1 and 4 workers and in reversed and shuffled orders.
2. CPU and wall are reported separately; a parallel speedup is not called a CPU reduction.
3. A quality-changing (Q-lane) rule would need its own holdout; none was adopted (see LEDGER: F18-002).
4. Online passes (DF27 scheduler, `yield` set) stay serial: their CPU share is the scheduler's contract.

**Reads.** `DF32_READS=SUMS.json` makes `lane.py` run `reads.py` after apply: the store is served with DF28's
loopback server (fixed local test keys) and every object is fetched whole, plus one 64 KiB range per object of
1 MiB or more, and compared with the SHA-256 recorded at ingest.

**Holdout.** Frozen in `FROZEN.md` before any holdout byte was fetched; run once, incumbent and close engine
interleaved lane by lane, after the engine was frozen (only the dropped frame memo changed after the dev panel).

**Profiles.** `TestDF32Profile` runs the CLI's `runAuthority` in-process (same runtime policy) under pprof; the
flat and phase summaries in `raw/` are from the incumbent on the dev panel.
