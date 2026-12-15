# F35 harness code

- `mklab.py`, `mklab2.py`: applied to a disposable copy of the pinned zeros3.go. mklab.py
  routes all 41 `X.Sync()` calls through `f35Sync` and adds the PUT ingest/commit timer and
  the lab start hook; mklab2.py adds commit-phase timers. Then copy `f35sync.go.txt` to
  `f35sync.go` and `zeros3_f35lab.go.txt` to `zeros3_f35lab.go` and build with `-tags f35lab`.
  (Stored as .txt so they never join the repository's root package.)
- `f35load/`: open-loop load generator and correctness oracle (own module, stdlib only).
- `srv.sh`, `run1.sh`: one run in the f35srv/f35cli cgroups; `delta.py`: run summary.
- `cells.py` (cells and arm environments), `drive.py PLAN` (runs a plan through run1.sh and analyze.py, retries void
  runs; `drive.v1.py` is the pre-fix version), `analyze.py RUN` (metrics.json), `compare.py DIR screen|confirm|heldout`
  (bands, deltas, guardrails, decisions), `tables.py` (markdown tables).
- `killtest.sh` (SIGKILL mid-load, reopen, oracle with `-inflight`, verify -deep), `foot.sh` (split vs txn footprint
  with random bodies), `footc2.sh` (C2 footprint after gc+repack).
- f35load verify mode: `-mode verify -putlog FILE` regenerates every body from its logged seed and checks ETags and
  read-back; `-inflight` for kill tests; `-rndbody` for uniform random bodies (must be given to both run and verify).
