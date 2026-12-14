# F35 harness code

- `mklab.py`, `mklab2.py`: applied to a disposable copy of the pinned zeros3.go. mklab.py
  routes all 41 `X.Sync()` calls through `f35Sync` and adds the PUT ingest/commit timer and
  the lab start hook; mklab2.py adds commit-phase timers. Then copy `f35sync.go.txt` to
  `f35sync.go` and `zeros3_f35lab.go.txt` to `zeros3_f35lab.go` and build with `-tags f35lab`.
  (Stored as .txt so they never join the repository's root package.)
- `f35load/`: open-loop load generator and correctness oracle (own module, stdlib only).
- `srv.sh`, `run1.sh`: one run in the f35srv/f35cli cgroups; `delta.py`: run summary.
