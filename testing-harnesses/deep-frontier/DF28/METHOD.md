# DF28 method

**Question.** After DF19–DF27, where does the integrated engine lose on the system frontier (allocation,
CPU, writes, latency), and which of those losses can be removed without changing what it stores?

**Starting engine.** research/next `e8e86c5` (DF27 close; engine qualified at `fcc250c`). Every comparison
below uses a binary built from that tree (`base`) against binaries built from DF28 commits (`cand`). Go 1.27.0,
linux/amd64, 4 vCPU, 15 GiB, ext4 on virtio; one host, measurements run one at a time unless stated.

**Inputs.**
- DF20 authentic histories (`DF20/fetch.py`, SHA-256 pinned): dev (typescript-js, mime-json, grep tar) and
  held-out (caniuse JSON, sed tar), 5 families x 8 releases, plus the npm tarballs of typescript (already
  compressed).
- S3 workload (`s3lane.py`): those 40 histories, 8 tarballs, 16 x 1 MiB seeded random, 256 x 4 KiB small objects
  (half random, half repetitive); 346.4 MB logical, each version under its own key so every system retains the
  same history. Exact SHA-256 of every whole read and every range.
- Generated scaling families (`TestDF28Scale`, DF24's shape): N families x 3 edited 192 KiB versions.

**Lanes.**
1. *Lifecycle* (DF20 harness, eager optimize + incremental placement every epoch, prune to 2 versions at the
   end): plans and pack bytes must be identical per epoch (`DF24/summarize.py`); report optimize CPU, final
   allocation including `plan-cache/`, device writes.
2. *Scaling*: unchanged whole-store pass, pass after one new version, slice scoped to one family (DF27's unit),
   fresh process, warm plan cache; plans (changes, planned bytes) must be equal across binaries.
3. *Cold planning profile*: one whole-store plan of the S3 workload after ingest, empty plan cache, pprof.
4. *Signed S3 system lane*: fresh store, PUT (4 streams), whole/4 KiB/64 KiB/HEAD reads, then for ZeroS3 the
   offline maintenance an operator runs (`authority optimize -apply`, gc, repack -recompress, compact, gc,
   verify -deep) and the reads again. RustFS 1.0.6 (pinned zip SHA-256 `4f0bf3fe…`) single node with the same
   keys; MinIO binaries are no longer downloadable (HTTP 410), so MinIO is NOT RUN. restic 0.17.3 (pinned
   `5097faed…`) backs up the same tree once (CDC + zstd, encrypted): storage and CPU control only, no S3 path.
   Allocation is `st_blocks*512` of the store directory; for ZeroS3 also without the disposable caches.

**Rules fixed before measuring.** A DF28 change that alters any plan, any stored byte, or any read result is not
an optimization and must be justified separately; none did. CPU gains are reported only with identical plans.
Plan-cache changes are judged on total allocation (authoritative + cache) and optimize CPU together.

**Not measured.** Real cloud, real media, power loss, other CPUs/filesystems, stores above ~350 MB logical.
