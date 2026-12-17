# DF37 frozen confirmation rules

Written before the holdout panel is fetched on this host or measured. Applied once; anything after is labeled.

## Mechanisms under test (candidate engine = this commit's `zeros3.go`)
1. Online rotation of the active segment (`maintRotate`, `segMgr.rotate`): quiet segment >= 4 MiB eligible,
   growing segment >= segTargetBytes/2 eligible, eligible >= 1/4 of the segment.
2. Backlog continuation in the runner (`maintRunner`, `MaintReport.continuation`): progress + budgeted work left
   -> next pass after max(1 s, pass wall x (100-duty)/duty), duty 50% when unset, never past the interval.
3. Dot MA19-002 / MA17-007 (exact refactors; covered by differential tests, not by these rules).

Incumbent = the same binary with rotation and continuation disabled (`runner-off`; `segRotateMinBytes=MaxInt64`,
`maintContinue=false`), which reproduces the DF36 engine (dev check: runner-off 46.8 MB vs DF36 online-quiet 47.8 MB).
Reference = `exclusive` (stop, `tier rebalance -apply` with offload, collect, restart).

## Lanes and inputs
DF31 lane harness (`TestDF31BenchServiceContinuity`), signed S3 on the real handler, 4 readers + 1 writer,
remote = in-process local S3 behind 20 ms / 200 Mbit shaping, `-maintenance-interval` scaled to 15 s.
Lanes per input: `runner-off`, `runner`, `exclusive`, `online-quiet` (passes back to back), in that order,
repeated twice with the order reversed the second time (runner first).
- H1 authentic: DF33 holdout panel (`DF33/code/fetch_holdout.py`), fixture families `h-ver,h-src` (70% of each
  key's versions; the writer PUTs the remaining versions, then authentic members of `h-npm,h-json,h-mix`
  (>= 4 KiB) over random keys).
- H2 control: same fixture, writer pool `h-rnd` (incompressible random and gzip tarballs).
- H3 synthetic: DF31's own text fixture (dev family; repeated only as a sanity lane, not a holdout).

## Primary metrics and acceptance (each on H1 and H2; medians of the 2 repeats)
- R1 exactness: 0 inadmissible reads, 0 failed requests in online lanes, `verify -deep` clean after each lane.
- R2 storage: `runner` final allocation <= 1.10 x `exclusive` and <= 0.90 x `runner-off`, or, when
  `runner-off` itself is within 1.10 x `exclusive` (no segment debt to remove), `runner` <= 1.02 x `runner-off`.
- R3 drain: `runner` maintenance wall (start to the first pass that finds nothing) <= 0.75 x `runner-off` when
  runner-off needs >= 3 passes; otherwise <= runner-off + 2 s.
- R4 foreground: `runner` GET p99 during maintenance <= max(1.5 x `runner-off` p99 during, runner-off p99 + 5 ms);
  longest stall <= 250 ms.
- R5 work: `runner` maintenance bytes written <= 1.25 x `runner-off`, remote PUT bytes <= 1.25 x `runner-off`
  (rotation places history the incumbent leaves hot; that work is the point, but is bounded).
- R6 remote hygiene: after each lane every remote object is referenced (`remote status`), no staging left.

Bounds come from the dev screening noise (p99 during 2-22 ms across identical-code lanes) and from the
service contract (no failed requests, bounded stalls); R2's 10% is about one segment of slack on these stores.
