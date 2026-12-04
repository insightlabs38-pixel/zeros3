# DF31 ledger

Run token 7419f2792cc4ac914f719f507b1dea48 (claim 7233393, superseding the empty-token claim 4093df5).
Base 3e947b1 (DF30 close). Main 2ac9cab unchanged. Go 1.27.0, 4 vCPU, 15 GiB, ext4 overlay.

## Reconciliation (00:35-00:50Z)

- Predecessors: DF23-DF30 closed on the first-parent history (DF26..DF30 *_EFFECTIVE). No DF31 marker before the claim.
- Audit ref origin/audit/df-f7-f14 at 6605a7e (F17 active). Open findings in DF31 scope: F8-005 (online
  maintenance keeps offloaded data local; destined DF31), F8-004 (dead bundle members never reclaimed),
  F8-006 (stub-less sidecar re-stamped retired on every collect), F8-007 (remote re-point with REMOTE.json
  missing). F14-001/F8-001 already fixed (collect gates) and kept.
- Operation map (source, not names): online today = gc, repack of mostly dead packs, optimizer slices (DF27),
  history prune (keep-versions), multipart expiry; all under maintMu with the B4 epoch/pin/condemn/swap,
  operation drain and reader-lease gates. Exclusive today = tier rebalance/move/init, remote
  offload/recall/collect, compact, versions prune CLI, namespace checkpoint, dictionary repair.
  So a store that uses tiers or a remote must stop serving to converge placement (F8-005 is the symptom).
- Bottleneck chosen: placement + remote lifecycle (rebalance, offload, collect). DF27 already decides
  when optimizer work runs; it is not rebuilt.

## Hypotheses and falsifiers

- H1: rebalance can run inside the online pass using its existing carry/condemn/swap/drain gates with the
  pass's marked scan feeding tier targets. Falsified by any non-admissible read, lost acknowledged body,
  verify failure or stranded staging under concurrent traffic and cuts.
- H2: offload/collect can run after the pass under maintMu with stub publication gated by the reader lease and
  body-before-rename registration. Falsified by a read error through a stub mid-publication, a stub
  published under a shared opener, or a remote object deleted while referenced.
- H3 (service continuity): online convergence keeps foreground p99 bounded while the exclusive window is a
  full outage. Measured with signed S3 traffic and a shaped remote.

## Checkpoints

- 00:58Z: §13d5 online placement + remote step; serve -maintenance-placement; F8-006/F8-007 fixes;
  gone-pack fixes in offload/status. Found and fixed during development: offload scanned locator
  entries retired by an online pass (stat of an unlinked pack); keeping a body registered beside a
  non-stub let a damaged stub verify through the overlay (caught by TestF8RemoteCollectFailsClosed),
  replaced by an explicit in-flight set. Focused suites (DF22, F8, F14, DF26, B4, FB03, rebalance,
  tier move, DF31): pass.
- 01:24Z: remote compaction of mostly dead bundles (F8-004) in placement selection
  (TestDF31RemoteCompaction: 10 -> 6 objects, 6 deleted, reads exact); OPERATIONS/ARCHITECTURE docs;
  service-continuity lane (zeros3_df31_bench_linux_test.go). Pilot (online vs exclusive, one sample each):
  online 0 failed requests, GET p99 4.5 -> 14.8 ms during 35.7 s of passes; exclusive 17.3 s outage,
  2,563 failed requests. Costs not yet comparable (writer active during online; verify counted in
  remote GETs) -> lane revised before the recorded runs.
- 01:16Z: 9 lanes recorded (raw/continuity.jsonl, files at a02403d + lane code). Allocation gap online vs
  exclusive explained by the writer's unsealed active segment (alloc_parts/hot_desc diagnostic runs).
- 01:24Z: dead_member_bytes in remote status; source map; engine frozen at ce93ff3 (sha256 ee47a34d...).
- 01:30-01:45Z: root suite 1899/243/0; race 0; fuzz; old reader; real-binary flag smoke. Audit ref re-read
  at b84e0cb (F17 optimizer research, no CRITICAL/HIGH). Close DF31_EFFECTIVE.
