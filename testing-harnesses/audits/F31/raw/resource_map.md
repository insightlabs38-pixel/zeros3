# F31 resource lifetime map (zeros3.go at research/next 7359d680a)

Each row: owner, size rule, lifetime, state (owned / borrowed / queued / constructing / cached / retired),
memory-limit awareness, and whether one process with several stores multiplies it. "lim" = GOMEMLIMIT.

## Memory: Go heap
| Consumer | Size rule | Lifetime | States | Limit-aware | Per store |
|---|---|---|---|---|---|
| chunk cache (ccache, clockShard x16) | 32 MiB (ZEROS3_CHUNK_CACHE_MIB); entries expire after 30 s | process | cached (copy on 2nd sighting, adaptive admission throttle) | no (authority offline sets it to 0) | yes |
| manifest cache (mcache, x8) | 32 MiB; single-flight loads | process | constructing (flight) -> cached | no | yes |
| ns page cache, xd prog cache, window cache | 32 / 16 MiB / off | process | cached | no | yes |
| plan-cache (DF54) | 256 MiB on disk + index | process | cached (disk) | no | yes |
| rgWinPool (DF84, per optimizer graph) | min(384 MiB, lim/4); oversize floor | one optimize slice | constructing -> borrowed -> retained -> retired | yes | per slice |
| planning sources (authWinCache of rgGraph) | 4 x largest in-memory object, in [48, 160] MiB | one optimize slice | constructing (flight) -> cached | **no** (F31: the 150 MiB live spike) | per slice |
| authIdxCache, authSketchBufs, xdOpScratch | fixed MiB-scale | slice / sync.Pool | owned | no | process |
| verify reuse budget (DF87/88) | min(64 MiB, lim/8); body byteGate; wide windows 1 below 1 GiB lim | one verify | borrowed under byteGate | yes | per run |
| authPiecePool (deep verify) | budget/2 | one verify | cached | yes | per run |
| ingest pipe (pipeSlots, pipeBufPool) | GOMAXPROCS/2 streams x 8 MiB inflight; 512 KiB + max chunk buffers | request | queued (slot) -> owned | no | process |
| bulk transfer (bulkBudget byteBudget) | bulkInflightBytes, cond-based | transfer | queued -> owned | no | process |
| remote page cache / read index | 64 MiB / 32 MiB | process | cached | no | per remote |
| remote reserveBudget (DF88) | remoteScanBudget 64 MiB, CAS | fill | borrowed | no | per remote |
| mark memo, journal probe | 64 / 256 MiB | pass / open | owned | no | yes |
| pack writer buffers (packWBufPool) | 256 KiB each, early sync at 16 MiB | pack | owned | no | process |
| stage window (repack) | 8 MiB / window of records per worker | pass | owned | no | yes |
| sync.Pools (flate writers, lz4 states, IR windows) | GC-cleared | GC cycle | retired until next GC | n/a | process |

GOGC doubles every retained byte (DF84); during open GOGC is 400 (openGCPercent). Pilot evidence:
optimize slices raised live heap from ~70 to ~240 MiB for a few seconds (heap profile: authWinCache.load
via manifestBytes 73 MiB + chunk cache copies 32 MiB + run buffers 23 MiB), so RSS reached 540 MiB
without a limit; with GOMEMLIMIT 320 MiB the runtime held Go memory at the limit at small GC cost.

## Memory: outside the Go heap
- Page cache: every pack read and write; deep verify reads the whole store (26 GiB read in a 30 s
  pilot under a 640 MiB cgroup, PSI memory some 1.0 s); the cgroup limit counts it and reclaims it.
- Open files: packFDCache (packFDLimit from RLIMIT_NOFILE), packHandles per worker (8 slots each),
  fds 80 idle -> 300 during optimize (pilot).
- Disk temp: staged replacement packs (maintenance-max-stage-mib, unlimited by default), plan cache,
  remote disk cache 1 GiB, multipart parts. Store grew 2.0 -> 3.4 GiB in a 30 s maint pilot because
  ingest writes outpace reclaim; this is load, not leak (reclaimed 1.4 GiB in the same window).

## CPU and concurrency
| Pool | Size rule | Quota-aware |
|---|---|---|
| maintWorkers (all parallelForState fan-outs) | min(GOMAXPROCS, 8); serve default GOMAXPROCS/2 | via GOMAXPROCS only (cgroup quota at start) |
| verify workers | maintWorkers(); deep bodies wn = workers/2 | same |
| optimizer bestDelta / features | pol.workers(); min(GOMAXPROCS, 4) | same |
| ZEROS3_PQ_WORKERS | min(4, NumCPU) | **no** (F28) |
| ingest pipe | pipeWorkers max(1, min(3, P-1)), 2 sum workers | same |
| ingest slots (slotGate) | 4 per CPU, at least 8; 30 s wait then SlowDown | same |
| casSyncWorkers / assembleWorkers | 4 / 2 | no |
| remote | fanout 8, 2 demand slots | no |
| prefixSlots (LIST) | GOMAXPROCS/2 | same |
| blockDecodeHelpers | GOMAXPROCS | same |
| fgGate | requests in flight; optionalFanout narrows compress-only passes (DF83) | n/a |
| -maintenance-duty-percent, -background-yield | wall-time duty and S3-activity delay | no feedback from CPU or latency |

No component reads cgroup throttling, scheduler latency or PSI; the only cross-subsystem signal is fgGate
(request count). Each worker pool is sized from GOMAXPROCS independently, so maintenance (P/2),
verify (P), optimizer (P or 4) and ingest (3 + 2) can all be runnable at once.
