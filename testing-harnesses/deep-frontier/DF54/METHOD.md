# DF54 method

**Question.** Measured as an integrated lifecycle (signed S3 ingest, online maintenance, churn, prune,
restart, reads), where does the current engine (DF53 close) still lose against comparable systems, and which
of those losses can be removed natively without changing what it stores or proves?

**Host.** 4 vCPU, 15 GiB, ext4 on virtio, Linux 6.18, Go 1.27.0 (raw/phaseA/hosts.txt). One timing lane at a time;
builds, tests and fetches never overlap a measured lane. Local loopback HTTP only: no WAN shaping, no real
provider, no power loss. Filesystem page cache is warm unless stated ("cold" = fresh server process).

**Lanes.**
1. *DF28 signed-S3 lane* (`DF28/s3lane.py`, unchanged): 346.4 MB, 320 objects, each version under its own key;
   PUT, whole/4 KiB/64 KiB/HEAD reads, offline maintenance (`authority optimize -apply`, gc, repack
   -recompress, compact, gc, verify -deep), reads again. Controls: RustFS 1.0.6 (same lane, no maintenance),
   restic 0.17.3 backup/restore of the same tree (`DF28/restic_lane.sh`). Same pins as DF28.
2. *Lifecycle lane* (`code/lifelane.py`, new): 14 epochs on one bucket. Epochs 0-7 bring release e of every
   history family (one key per family, overwritten: real history) and of a compressed tarball family; every
   epoch overwrites 32 of the 4 KiB small objects, deletes 8, creates 8, and rewrites 2 of 16 x 1 MiB random
   objects. Retention 3 versions per key. ZeroS3 `serve -maintenance optimize` with the server's own keep-K
   prune; after each epoch the client asks for passes until the optimizer queue is empty (fixed state), so
   maintenance CPU is the server's user+sys during convergence. RustFS uses AWS versioning and the client
   deletes older versions by version ID (ZeroS3 has no AWS Versioning API: its history is not readable over
   S3, a contract difference reported, not hidden). Epoch 7 ends with a stop/start (cold restart). After every
   epoch: all current objects whole, RustFS noncurrent versions by ID, 200 random 4 KiB ranges, all exact by
   SHA-256; allocation (st_blocks) total and without plan-cache/remote-cache; server CPU, VmHWM, fds.
   At the end: `verify -deep` and `zeros3 versions` per history key.
3. *Attribution labs* (`code/zeros3_df54lab_test.go.txt`, copied into the root for a run, never committed
   there): whole-read profile of the maintained DF28 store; online-policy optimize of a store halted just
   before an epoch's passes; the server itself under a CPU profile (`TestDF54Serve`).

**Inputs.** Development: DF20 histories (typescript-js, mime-json, grep tar, caniuse JSON, sed tar; 8 releases;
typescript npm tarballs), hashes checked against DF20/fixtures.tsv. Holdout h54: `code/fetch54.py`, rule fixed
before fetching (FROZEN.md): pdfjs-dist, ace-builds, mathjs, less, plotly.js-dist (8 stable releases before
2026-01-01, sha512-checked), plotly tarballs as compressed control.

**Discipline.** Development screens (raw/dev) chose the mechanism; FROZEN.md was committed (d49e4938) before
the h54 fetch. Arms interleaved base cand cand base. CPU is user+sys, never wall alone.
