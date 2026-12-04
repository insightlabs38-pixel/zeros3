# DF31 method

## Question
Which maintenance still needs a stopped server, and can the largest of it run online without weakening the
existing safety contract? Source mapping (LEDGER) showed that tier placement (`tier rebalance`) and the remote
lifecycle (`remote offload|collect`) were exclusive-only, while gc/repack/prune/optimize already ran online
under the B4 epoch protocol. DF31 moves the former into the online pass instead of adding a new mechanism.

## Design (zeros3.go §13d5)
- Placement reuses the pass: the marked scan feeds `tierTargets` through the existing observer; misplaced
  sealed T0 packs are classified exactly as `tier rebalance` does and appended to the pass's doomed set within
  the pass budget and the destination tiers' free-space floor; the carry gets the policy as its destination.
  Condemnation, pins, the locator swap, the operation drain and the reader lease are unchanged, so foreground
  readers/writers observe a placement rewrite exactly like a repack rewrite.
- Remote step after the epoch, under maintMu: offload (DF22 order: upload, HEAD, read back + SHA-256,
  sidecar, stub), at most 1 GiB per pass; stub publication only under the exclusive reader lease (another
  process's shared view would not know the stub); the body is registered before the rename and an explicit
  in-flight set keeps registerRemoteDir from dropping it. Collection uses `remoteCollect` unchanged
  (F8-001/F14-001 gates), at most once per grace period while something is collectable.
- Remote compaction (F8-004): live members of objects whose live members are under the repack live percent
  are carried like misplaced packs; the remote step re-offloads them and the old object retires whole.
- F8-006: a stub-less live sidecar is renamed retired by an applied collect (grace from that moment).
  F8-007: `remote init` refuses when stubs exist and REMOTE.json is unreadable.

## Fault model and tests (zeros3_df31_linux_test.go)
- Lifecycle with 3 readers + 1 writer during passes; every read must equal a body acknowledged or in flight
  for its key; deep verify after convergence, after reopen and after deletion/prune/collection.
- Offload cut at each publication boundary (after upload, after verify, after sidecar, after stub) with
  readers running; reopen; exact reads, deep verify, convergence, every remote object referenced, no staging.
  Cuts are in-process panics (process-death analogue), not power loss.
- Shared opener (reader lease) present: the pass defers, nothing is published; converges after release.
- Compaction of pruned bundles. Existing DF22/F8/F14/DF26/B4/FB03/rebalance suites guard the shared code.

## Service-continuity lanes (zeros3_df31_bench_linux_test.go)
Same synthetic fixture per lane: 20 keys x 5 versions, 0.2-3.05 MB text-like bodies with ~15% region change
per version (CDC-shared history), written through the segment ingest path a server uses. Remote: in-process
ZeroS3 S3 endpoint behind df22Net (20 ms RTT, 200 Mbit/s each way) - emulation, not WAN.
Foreground: 4 SigV4 readers (70% whole GET, 30% 64 KiB range) and 1 writer (256 KiB PUT every 50 ms) on the
real handler, fixed port. Phases: 5 s before, the maintenance work, 5 s after.
- exclusive: stop server; `tierRebalance` (apply, offload); `remote collect -apply`; start server.
- online-quiet: placement passes back to back while readers run, writer idle (same final work as exclusive).
- online-idle: the same with readers idle too (maintenance CPU alone).
- online / online-duty50: writer active (work grows during the run), duty 100% / 50%.
Lanes alternate; one shared 4-vCPU VM, so CPU figures are process-wide (server, clients, remote endpoint).
