# DF80 · Remote pack read, range scheduling and cache economics

**Baseline:** `research/next` 22ab85f5 (DF79_COMPLETE); 4 vCPU, Go 1.27.0. A real signed `zeros3 serve` endpoint on loopback
behind `code/netproxy`, DF55's shaper with 5 ms of kept token credit (the old one ran one flow at ~77% of its rate and favoured
concurrency). RTT/Mbit regimes 2/1000, 80/100, 80/1000; `code/lane.sh` restores one snapshot pair per run; receipts in `raw/`.

## Cost map (development set h55b: 62 MB, 3 remote packs, 32 MB)
- **Scans** (recall, tier move, verify -deep stream) held one GET in flight. The next 4 MiB window started only after the
  current one was read, so each window paid an RTT. Recall at 80/1000: 1.0 s link span for 0.34 s of transfer.
- **verify -deep** decodes twice: the pack stream proves records (610 ms CPU), then the whole-object pass re-reads every chunk
  (660 ms); LZRC is 79% of CPU (`raw/profile-verifydeep.txt`). If the offloaded bytes exceed the caches, the second pass finds
  its seeded pages evicted and refetches one record per GET, serially: 659 GETs and 33.6 s instead of 14 GETs and 1.5 s.
- **Point reads** 1 RTT; clustered ~1.85 GETs per 8 reads. Disk-cache restart: 0 GETs, dense slots (31.76 MB alloc/31.86 apparent).

## Native changes (§13g; each has a control variable)
- **Pipelined scan windows** (`remoteScanDepth`, 2 = DF55). A window becomes *near* once its remaining bytes, at its measured
  arrival rate, will land within one RTT (TIP's prefetch horizon; perf-book §9.1 breaks the serial chain). The next window
  starts then. A sequential streak may hold 4 windows, under half the process budget. A reader that falls behind (a window
  ahead already finished) holds 2 until it waits again.
- **Concurrent recall** (`remoteRecallPacks`, 1 = serial). Up to 4 packs at once. Each pack still copies, syncs, verifies and
  renames on its own. The space check charges packs in flight; a pack that fits only once they land waits rather than failing.
- **Demand fan-out slots** (`remoteDemandSlots`, 0 = shared): prefetch fills and scan windows use at most 6 of the 8 slots.
- **Sequential readahead for cached readers** (`remoteReadahead`). A stream is a run of misses on one object. After 3 misses
  or 256 KiB, the next window is prefetched, and again when the reader passes the window's middle. Windows start at BDP/4 and
  double up to aheadBytes or an eighth of the cache. Requests go through prefetch's in-flight bound and deduplication, and the
  stream table is fixed (16 entries). Planned readers hit and never start a stream. Thresholds came from screens: a 2-read
  start added 22% bytes to clustered reads (`raw/dev-h55b-labels.txt`).
- **Strict disk-cache bound.** `put` checked the bound, then wrote: concurrent fills overshot it together (up to 1.75x in
  `TestDF80DiskCacheBoundConcurrentPuts`, baseline 5/5), and a page written to a file evicted meanwhile leaked its count. Now the
  slot is reserved under the lock before the write. Readahead's extra fills had exposed this (`TestDF23DiskCacheEviction`).

## Confirmation (untouched set c80: 52 MB, 2 remote packs, 18.9 MB; base, cand and an A/A copy interleaved; `raw/confirm-*`)
| median of 3 | 2/1000 | 80/100 | 80/1000 | A/A |
|---|---|---|---|---|
| verify -deep, 8+8 MiB caches | 2.48 → 1.46 s, 498 → 62 GETs | 29.4 → 3.84 s, 498 → 44 | 28.4 → 2.49 s, → 37 | ≤ 5% |
| recall | 1.09 → 1.03 s | 2.68 → 2.40 s (−10%) | 1.33 → 1.13 s (−15%) | 0.4–12% |
| tier move | 1.10 → 0.96 s | 2.75 → 2.46 s (−11%) | 1.37 → 1.19 s (−13%) | ≤ 3% |
| verify -deep, default caches | 1.53 → 1.57 s | 2.66 → 2.42 s (−9%) | 1.69 → 1.57 s (−7%) | ≤ 6% |

Bytes: +0.4% (small-cache verify), +1.2% (clustered), else equal. Point, clustered, range, whole, local reads: p50/p95 within A/A.
Costs: RSS +3 to +12 MB in scans, foreground HWM +2–5%. Dev set h55b recall: 1.62 → 1.12 s (80/1000), 3.93 → 3.33 s (80/100).
*Limits:* demand slots did not cut the mixed-load tail (every wait over 20 ms was on a page in flight for a speculative run,
IDEAS 1); they stay as a free bound. One-pass deep verify and seed admission touch shared verify logic (IDEAS 2–4).

## Tests and DF81 interface
`zeros3_df80_test.go`: pipeline exactness, single fetch and depth/budget/slow-reader bounds; recall concurrency, room for one pack,
no room (ENOSPC, nothing published); demand slots; readahead (sequential, random, small-cache verify, damaged answers); disk bound.
`TestDF23DiskCacheTorn` counted GETs while a readahead window still streamed (3/12 retired, baseline 0/8): it now waits
for in-flight GETs, assertion unchanged. Remote families pass native, retired and under targeted `-race`. DF81 layouts never read
remote bodies: no interface changed. Producer sums unchanged. Confirmation ran on 484ce5892 (before the disk-cache reservation).
