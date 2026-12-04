# DF31 · Online placement and the remote lifecycle

**Verdict: DF31_EFFECTIVE** (scope and limits below). Before DF31, a store with a tier policy or a remote had to
stop serving to converge: `tier rebalance`, `remote offload` and `remote collect` needed exclusive ownership.
Online maintenance also turned offloaded data back into local packs and never sent it out again (F8-005).
`serve -maintenance-placement` now does all three inside the existing online pass, plus remote compaction
(F8-004). On the lane below the exclusive window was an 18 s outage with ~2,500 failed requests. Online
convergence did the same placement work with **0 failed requests** and similar CPU. Engine `zeros3.go` sha256
`ee47a34d…`, tested at `ce93ff3`. [Method](METHOD.md) · [Reproduce](REPRODUCE.md) · [Ledger](LEDGER.md) · [Raw](raw/)

## Engine changes (zeros3.go §13d5; no persistent format change)

| change | evidence |
|---|---|
| **Online placement.** The pass's marked scan feeds the tier targets of `TIER_POLICY.json`. Misplaced sealed packs from T0 are classified as `tier rebalance` would and join the pass's rewrites. They stay within the pass budget and the destination tier's free-space floor, and go through the unchanged carry, condemn, swap, drain and reader-lease gates. Placement is skipped when the live set has damage. A malformed policy disables only placement. | `TestDF31OnlinePlacementLifecycle`: 3 readers and 1 writer run during the passes. Every read is a body acknowledged or in flight. Deep verify passes after convergence, after reopen and after delete, prune and collect. The DF30 binary's own `tier rebalance` dry run on an online-converged store finds 3/3 packs compliant, and its `verify -deep` passes ([oldreader](raw/oldreader.txt)). |
| **Online offload and collection.** These run after the epoch, under maintMu, with at most 1 GiB of offload per pass. A stub is published only under the exclusive reader lease. Its body is registered before the rename, and an in-flight set stops `registerRemoteDir` from dropping it. Collection is the unchanged `remoteCollect` (F8-001 and F14-001 gates), run at most once per grace period while something is collectable. Missing credentials only disable the remote step, and the pass reports it. | `TestDF31OffloadCuts`: the offload is cut after upload, after verify, after the sidecar and after the stub, with readers running. On reopen, reads are exact, verify passes, the store converges, every remote object is referenced and no staging is left. `TestDF31SharedOpenerDefersStubs`: with a shared opener present, nothing is uploaded or published. |
| **Remote compaction (F8-004)** and **re-offload (F8-005).** When the live members of an object hold less than `-maintenance-max-live-percent` of it, they are carried into a new cold pack. The remote step then offloads that pack, and the old object retires and is collected. `remote status` reports `dead_member_bytes`. | `TestDF31RemoteCompaction`: bundles pruned to one live member each go from 10 to 6 objects, 6 are deleted, and reads are exact. |
| **F8-006**: an applied collect retires a live sidecar that has no pack beside it, so its grace runs from then instead of restarting forever. **F8-007**: `remote init` refuses when stubs exist and REMOTE.json is unreadable. | F8, F14 and DF22 suites. |

Fixed during development: offload, `remote status` and the candidate scan now skip locator entries that an
online pass has retired. Before, offload failed with `stat` of an unlinked pack. A first attempt kept a stub
registration beside any non-stub file. `TestF8RemoteCollectFailsClosed` caught that this let a damaged stub
verify through the overlay, so it was replaced by the explicit in-flight set.

## Service continuity (signed S3 on the real handler; remote = local S3 endpoint behind 20 ms / 200 Mbit emulation)

Same fixture per lane: 20 keys × 5 versions, 163 MB allocated. There are 4 readers (whole GETs and 64 KiB
ranges) and 1 writer of 256 KiB PUTs. Values are medians of 2 samples per lane ([summary](raw/continuity-summary.txt), [receipts](raw/continuity.jsonl)).

| lane (same work: history to cold, offload, collect) | work wall / CPU-s | failed requests | longest stall | GET p50 / p99 during (before 0.33 / 4.2 ms) |
|---|---:|---:|---:|---:|
| exclusive: stop, rebalance + offload, collect, restart | 18.4 s / 44.9 | **2,467** | **18.4 s** | (server down) |
| online, readers idle (maintenance alone) | 20.6 s / 39.5 | 0 | none | none |
| online, readers active | 22.1 s / 81.5¹ | **0** | 36 ms | 0.31 / 3.6 ms (max 56–74 ms) |
| online, readers + writer (work grows) | 37.8 s / 139¹ | 0 | 37 ms | 0.32 / 5.9 ms; PUT p99 54 ms |

¹ The CPU figures are for the whole process: they include serving 6,900–8,700 requests/s and the in-process
remote. Bytes are comparable: online wrote 34.8 MB and uploaded 34.3 MB; exclusive wrote 39.7 MB and uploaded
38.1 MB. Online publishes one object per pass (9 objects, against 3–4 for exclusive).

**Not equal on one point:** after the run the online stores hold 48 MB against 26 MB. Online placement only
touches sealed packs. The writer's active 32 MiB segment stays hot (raw) until it seals. Stopping the server
seals it, so the exclusive rebalance also moved that segment's history ([alloc split](raw/continuity.jsonl)
`hot_desc`). This debt is bounded by one segment and is not cleared online.

**Continuous writes:** duty-50 passes with the writer active ran for 302 s, 60 passes, and never reached zero
debt. The debt stayed at one fresh history pack per pass, and each pass published one ~6 MB object. Over a
1 h default interval this would batch. It shows one object per pass, not a convergence failure: 0 failed
requests, GET p99 2.1 ms, one 556 ms GET outlier.

## Qualification ([receipt](raw/qualification.txt))

The full root suite ran from one binary built at `ce93ff3`, in 10 partitions: **1,899 PASS, 243 SKIP,
0 FAIL** (the skips are env-gated lanes and fixtures). Targeted
`-race` on DF31, DF22 remote, F8, F14 and B4 found 0 races. Also run: vet, gofmt, the source map (54
entries), the standalone stdlib-only build, 30 s fuzzing of each of the sidecar and Content-Range parsers, and the old-reader check above. The
serve flag was checked on the real binary: it refuses to start without `-maintenance`, and starts with
`all`. The cuts are in-process panics, not power loss. Real cloud, real media and power loss: NOT RUN.

## Limits and handoffs

- **Not touched online:** loose chunks (`tier rebalance` packs them, the online pass does not), the active
  segment (see above), recall, and `tier move`/`init`. These stay exclusive.
- **Each pass repeats O(packs) work.** It classifies every sealed pack by reading the pack index (1.7 ms
  for about 75 packs here), and it runs a full live scan before each offload that has candidates. Packs
  kept local because they hold live manifests are memoized; nothing else is.
- **A pass deferred by a shared reader (`verify`, `stats`) also defers the remote step.**
- Online offload makes smaller objects than one offline offload, because each pass's carry is its own
  object. Bundling them across passes is open.
- **Audit items in scope, all handled:** F8-004, F8-005, F8-006 and F8-007 are fixed. F14-001 and F8-001
  stay in force. F8-002 (store-copy identity) needs an owner decision and is untouched. The F14 DF31 queue
  item "prefix fetch / read index v2" (F13-005) is read-path work and was not part of this mission.
- Remaining frontier: seal or carry the active segment's history online; pack loose chunks online; batch
  offload across passes; let DF27's scheduler size placement slices; make the repeated classification and
  scans incremental.
