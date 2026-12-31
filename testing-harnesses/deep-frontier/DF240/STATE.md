# DF240 state

- Status: **DF240_READY**. Report: README.md. Contributor slot 1 of group DF240-DF243; DF243 integrates, qualifies and publishes.
- Owner token: df240-13af36d30602. Lease claimed 2026-12-31T22:01:56Z, RELEASED 2026-12-31T23:40:43Z; renewal stopped.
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

## Outcome (READY)
- Candidate: ba2d4f1d1292679c63a162db5348e6be65413dcd, zeros3.go blob c047ba2d (sha256 4f8260c7d08a29e1), zeros3_df240_test.go blob fccd27b5;
  docs/OPERATIONS.md (archives: cores of a running server; patches: limits), docs/ZEROS3_PROTOCOL.md (discovery host, patch_max_bytes),
  testing-harnesses/z4/c1/srcmap.py (entry 16zz5). The commits after it hold only this batch's report and state.
- Implemented as selected, with one change of policy found by the lab: loans also wait until no S3 request has begun within lendQuiet
  (100 ms); the scheduler signal alone let small GETs reach p99 29 ms. Patch streaming as selected; server limit 1 TiB, bounded by free space.
- Evidence: raw/export_ab.jsonl (export alone 79-83 s pin, 24-25 s lent, byte-identical; S3 GET p99 0.50-0.67 pin, 0.63-0.67 lent, 27-30 ms
  always-lend), raw/patch_stream.txt, raw/costmap.txt, raw/tests.txt (25 tests normal, 9 retire-all, 4 race), raw/defects.txt (12 of 12).
- Not done (measured, in README limits): bounded file tree client (DF197 supplementary item: batch work records and map rows held whole);
  DF211's memory of incremental archives is not reduced (each loan adds about 88 MB, within the budget rule); no soft memory limit
  from cgroups. Nothing else of the assignment remains.
- For DF243: TestDF45ProducerIdentity needs ZEROS3_PRODUCER_UPDATE=1 on the combined tree; costs of the 5 new tests in raw/tests.txt; no gate run.
