# LR1160: visibility-batch queueing vs. journal work

DF123/124 `rootGroupCut` uses the existing 8 MiB segment-record
cap in transaction mode and does not cut through submissions.
Live deletes may journal and archive old versions while adding
zero new segment-record bytes. Thus byte cap is not a cap on
CPU, journal frames, or time to notify a small request. The
single-filesystem results in MA4788 also show why no-op response
timing does not price full durability work.

## Relevant primary literature

- [Autonomous Commit, SIGMOD 2025](https://lamduynguyen.github.io/assets/pdf/latency.pdf),
  sections 2–3 and 5: separates ready-to-durable, acknowledgment
  and dependency queueing in a multilog engine. Borrow the phase
  boundaries for instrumentation, not its device assumptions or
  independent commits: ZeroS3 has one ordered namespace journal.
- [BtrLog, VLDB 2026](https://arxiv.org/pdf/2606.27051),
  sections 3–4: parallel/quorum appends can still require
  acknowledgment in LSN order and contiguous recovery. This is
  a useful constraint analogy, not a proposal to add replication.
- [F2FSJ, OSDI 2025](https://www.usenix.org/conference/osdi25/presentation/cui)
  and [DJFS, FAST 2025](https://www.usenix.org/system/files/fast25-yoo.pdf),
  section 6: finite transaction scope exchanges interference
  against coalescing at a different layer. Don't infer a ZeroS3
  flush duration from their hardware/workloads.
- [Tidehunter, VLDB 2026](https://www.vldb.org/pvldb/vol19/p3786-zablotchi.pdf)
  permanently locates large values at log positions. ZeroS3's
  journal tracks roots and segments hold publication units; value
  relocation/reclamation is a different experiment from queueing.

## Exact ordinal model, not latency or a patch

Compare seven live-delete submissions at 64, 256 or 1000 roots
and four one-root puts, under stock geometry or an additional
FIFO root count cut. For 1000 roots the 1024-row bound changes
one modeled barrier to seven; a PUT ahead of the deletes waits
for 1003 other root preparations instead of 7003, but one at the
tail still waits behind 7003. The tighter 256-row bound costs
eight barriers and cannot split one 1000-root submission. These
are batch geometry counts only: no rate, p95, filesystem or
scheduler claim.

Hold a policy patch. First instrument actual queue wait, locked
preparation, durability and notification on signed mixed traffic
with isolated and sustained arrivals, and measure sync counts.
An added group boundary also changes the collective failure
surface. Require crossing-boundary duplicates/conditions,
publication-unit replay, individual outcomes and error ordering
before proposing any change.
