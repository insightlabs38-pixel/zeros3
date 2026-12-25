# DF165: the remote disk cache keeps what is dear to fetch again

Baseline research/next 0ab0dc7f (DF160-DF163, engine 24ce0cc2). Contributor slot 2 of DF164-DF167. Changed: the disk page cache of section 13g
(`remote-cache/`) and what maintenance does to it. No object, pack, sidecar, feature, command or setting changed; the cache stays disposable.

## What was wrong with the cache of the pin (one file per remote object, whole files evicted by last use)
- **Order.** A restart forgot it: files not yet touched left first, in name order. A scan displaced what small reads need, and every page was written.
- **Space.** 16 KiB + 8 byte slots straddle blocks: up to 8% over the bound on disk. Pages written again after a restart were counted twice, so it
  evicted with room left (93 to 66 MB during a second deep verify).
- **Rewrites.** Records that maintenance moves to a new remote object lost their cached pages; pages of the retired object stayed.
- **Two clients.** The first concurrent readers of a store could open two clients on one cache directory.

## What is there now
1. **One sparse file and an index** of 64-byte records, one per extent of 8 neighbouring pages of one immutable object. Eviction punches the extent out. Page
   CRCs cover the object's identity, so torn, stale or reused space is a miss. Readers check digests exactly as before.
2. **Retention by work saved.** Every request credits its extents with what they would have cost: a share of a round trip plus the transfer. Of 32 random
   extents the one with the least credit per page and time leaves. A new one worth less than twice that is not written. Credit survives a restart.
3. **Rewrites keep the heat.** Cached units of live records are noted before a rewrite; when the new pack has been offloaded, its pages are filled from the
   verified local bytes, without a request. Maintenance reads earn no credit, and a retired pack's pages leave at once.
4. One process owns the cache (file lock); a second one reads it and writes nothing. One client per store.

## Why this policy (code/sim on development traces, raw/policies-dev.txt; time model 20 ms per GET, 50 MB/s; pin = 1)
Page LRU 1.00-1.09, S3-FIFO 0.94-1.05, sampled hits/age 0.88-1.00, this one 0.76-0.91, with page-optimal Belady at 0.67-0.81. Pages chosen singly break up runs, and each hole
costs a GET: that is why the pin's whole files beat LRU. Not kept: ghost lists, credit for hits in the memory cache, longer memory (up to 2.2 times worse when the
popular release changes). The estimate of the link hardly matters (8 to 500 pages per round trip: within 3%). TinyLFU was not simulated.

## Held out (plan in code/HOLDOUT.md; 17 releases of 5 packages, 543 MB, 125-149 MB remote; 10 ms, 400 Mbit/s; raw/holdout.txt)
140 runs, every byte equal. Seven traces, two pack sizes, a restart in each. New / pin:
| disk cache | GETs, mean (worst row) | bytes fetched | pages written | CPU | peak on disk |
|---|---|---|---|---|---|
| 16 MiB | 0.94 (1.03) | 0.95 | 0.69 | 0.97 | 16.8 against 17.9 MB |
| 32 MiB | 0.91 (1.01); A/A 1.01 | 0.93 | 0.76 | 0.96; A/A 0.99 | 33.5 against 35.3 MB |

- Hot small reads: GETs 0.77-0.92, mean latency 5.0 to 4.6, 4.1 to 3.6, 4.9 to 4.3 and 3.7 to 3.1 ms. Beside scans 0.82-0.91. Where all fits: level.
- **After a rewrite** (every other release deleted, DF118's cost rule at standard prices, 64 MiB cache, restart; raw/holdout-life.txt): the same reads cost 7 GETs
  instead of 890, and 2 instead of 438. With the default fixed rule little is rewritten: 0 against 1, and 2 against 46.
- The cache itself at 1 GiB (raw/micro.txt): put 8 against 20 us, get level (8 readers 2-9% fewer per second), 2.0 against 2.4 MB of heap; opening takes
  4-5 ms and closing 5-6 (pin: 0.1 and 0).

**Missed:** the plan expected a GET mean below 0.9; it is 0.94 and 0.91. The development gain in loops (0.4) did not show, as the held-out loop fits the cache.
**Costs:** while objects are rewritten, 2.3 times the pages are written locally, and up to 13% more bytes fetched (GETs +3%). One row's p99 rose (one-time reads, 2 MiB packs, 32 MiB: 16.1
to 20.6 ms). First-read times after a restart are single samples and say nothing.

## Limits
- One host, loopback with a network model, seeded request sequences over authentic files: no production trace, and caches of 16-64 MiB stand in for 1 GiB.
- Heat between a rewrite and its offload is in memory (32768 records): a restart in between, or `maintain` and `remote offload` as separate commands, loses it.
- The bound covers page and index bytes, not the file system's own extent blocks. Without hole punching a full cache starts over. Power loss was not tested.
- "Atlas" E1/P6/X2 is in no branch; DF22/23/80/98/117/118/131/134/156-159 and the source were used.

## For DF167 (and DF164, DF166)
- **Interfaces:** `remoteDiskCache.get/put(id, page, ..., cost)`, `remoteStore.pageCost(run)`, `diskID`, `noteHeat`/`carryHeat`, `remoteQuietPack` for further maintenance reads of
  remote packs. A tier transition that writes a new object calls `carryHeat` with the verified local bytes; `remoteRetireStub` frees pages.
- **Merge:** a trial merge with DF164 at fda6c8d1 had no conflict; both touch `remoteStore.fill`. A fill that DF164 drops needs no cleaning up here.
- **Persistent:** only `remote-cache/pages` and `index` (magic `ZRC2`). Old and new builds each delete the other's files at open. No feature, section number or route taken.
- **To regenerate** (not run here): source map, `rgProducerSource`/`rgProducerSums`. Costs of the 8 new names: raw/tests.txt.
- Changed fixtures: TestDF23DiskCache{Corruption,Torn}, TestDF80DiskCacheBound, TestDF88 (two helpers), TestF12RemoteDiskCache follow the new files; their assertions stay, and DF80's
  also checks allocated bytes now.
- **Known failure of the pin, not fixed here:** `TestDF80Readahead/random` fails in normal mode on the pin and on this engine alike (60 of 60 runs each; one read-ahead
  window for random reads). It passes in retire mode. Read-ahead is DF164's domain; expect it if the gate runs that test natively.
- **Tests:** raw/tests.txt: focused, both modes 0 failures but that one; race clean. raw/defects.txt: 9 of 11 planted defects caught, the other two change nothing. Reproduce: code/fetch165.py, code/build165.sh PIN, code/holdout.sh, code/score.py.

