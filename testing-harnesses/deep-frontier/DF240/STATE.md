# DF240 state

- Status: ACTIVE (claimed). Contributor slot 1 of group DF240-DF243; DF243 integrates, qualifies and publishes.
- Owner token: df240-13af36d30602. Lease claimed 2026-12-31T22:01:56Z, expires 2027-01-01T01:30:00Z (renewed by checkpoint commits).
- Baseline pin: research/next 04a606878c3af11953cc58790b31e7f6a3842b97 (DF236_COMPLETE DF237_COMPLETE DF238_COMPLETE DF239_COMPLETE
  DF236_DF237_DF238_DF239_INTEGRATED, all leases released). Tested source 50c87e6e, engine blob 3f1561c4; DF239 raw/gate.txt:
  fast PASS 194 s, authority PASS 974 s on 50c87e6e.
- Predecessor slot DF236: DF236_READY 38499809, released, integrated in the pin. No recovery needed.
- Supplementary (owner, for DF240): DF197 client-side materialization of whole file-tree maps; DF210 1 GiB in-memory patch
  application; DF211 single-core online workspace export and memory of incremental archives. Candidates, not mandatory.
- Cost map (pin, probes on this host, 4 vCPU, 15 GiB; /home/user/lab, receipts to raw/):
  - Online exports in archive containers run on ONE core by design: exportArchive passes workers 1 ("as for bundles"), a
    workspace export online asks none. Workspace export of 33k changed files (lzma): online 64 s wall = 64 s server CPU; the same
    file offline: GOMAXPROCS=1 73.9 s / 353 MB, 4 workers 21.8 s / 617 MB (+~88 MB a worker), byte-identical. 87% of CPU in the
    LZRC encoder (find/parse). Three cores idle while a client waits; a small host cannot afford 4x88 MB either.
  - Patch apply -endpoint: the client reads the whole patch into memory (make n) and refuses above 1 GiB; 900 MB patch: client
    peak RSS 1737 MB (1.93x), server 124 MB (spools to tmp).
  - Tree client: sync of 200k small files 346 MB RSS (whole map in an in-memory store, SyncDir), import 923 MB; offline writer
    design, a redesign of 16za (not selected, see below).
  - Loopback volume export 900 MB raw: 2.6 s (350 MB/s) against 3.3 GB/s cp from page cache.
- Compared: (a) host-aware bounded execution for large movements: one store-wide lender of cores (cgroup-aware CPU count) and
  memory (GOMEMLIMIT / cgroup / RAM) that online archive and changes exports borrow from per block, lent only while the Go
  scheduler shows idle capacity and no foreground contention (runtime/metrics), plus patches applied by stream; (b) local direct
  reads of immutable packs by descriptor passing (SCM_RIGHTS, pread/mmap): fast, but a pack holds other owners' records and many
  records are coded, so it is admin-only and partial; (c) declared device geometry / zoned placement: no zoned media here, packs
  are already append-only, no evidence of a residual. (d) bounded tree client: needs a streaming writer for 16za, large.
  Selected (a); (d) kept as measured limit unless time remains.
- Selected scope: `hostBudget` (cores, memory limit and its source) in discovery and stats; `coreLender` in Store: guaranteed one
  worker per export as today, extra workers lent per block from cores-1 minus lent, limited by memory budget / per-worker cost,
  granted only while the scheduler is calm (sched latency, idle CPU) so foreground S3 keeps its share; exportArchive and
  exportChanges use it. Patch apply streams the file (no in-memory copy, stdin spooled), server limit by free space not 1 GiB.
- Baseline: pin online export (1 worker), offline 4 workers, foreground GET latency during an export; patch client RSS.
- Invariant: output bytes of an export are identical whatever is lent (ordered emit); foreground S3 latency during an export not
  materially worse than with one worker; memory of lent workers within the budget; a patch applies with client memory independent
  of its size.
- Seam: archiveOrdered gains a lender; DF243 adds a records root kind to writeArchive (15n): no shared function changed beyond the
  worker count. DF241 (lifecycle) and DF242 (Iceberg) do not touch these.
- Next: implement lender + exports; lab of latency; patch streaming; tests.
