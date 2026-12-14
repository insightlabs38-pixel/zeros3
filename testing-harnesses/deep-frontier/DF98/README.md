# DF98 · Remote I/O, range scheduling and cache economics (pair-2 contributor)

**Baseline:** research/next e2a62797 (DF95_DF96_INTEGRATED), shared with DF97. Host: 4 vCPU, 15 GiB, Go 1.27.0, no PMU.
**Lab:** a real signed `zeros3 serve` endpoint on loopback behind DF80's netproxy shaper, driven by DF55's loadgen
(code/lane.sh, code/screen.sh, code/pooled.py, which pools foreground operations over reps). Each run restores one
snapshot pair. Sets: dev h55b (62 MB, 3 remote packs, 32 MB) and held-out c98 (code/mkset98.py: 41 MB, 3 packs, 21 MB,
fixed before tuning). Regimes: unshaped, 2 ms/1 Gbit, 80 ms/100 Mbit, 80 ms/1 Gbit. Caches: default, and 8 MiB memory
+ 8 MiB disk (below the working set). An A/A copy of the candidate binary runs interleaved with every comparison.

## Cost map (raw/costmap*, raw/trace-*, raw/tracef-*)
- Scans are at the wire floor: recall/tier move/verify -deep take 1.0-1.3 s at 80/1000 and 3.2-3.6 s at 80/100 for 32 MB.
  Point reads cost 1 RTT (p50 83 ms), range reads 1 RTT plus transfer, clustered reads 1.83 GETs per 8-read cluster.
  With caches below the working set, verify -deep fetches 64 MB for 32 MB (the whole pass refetches; DF97's ordering).
- **Foreground tail beside whole readers** (mixed lane, 8 MiB caches): 4 KiB p99 410 ms at 80/100 against 90 ms
  isolated. A lab-only trace (code/trace_patch.py) classified every remote read of 64 KiB or less. The fan-out semaphore is not the
  cause (demand slot wait p95 0 ms). The slow reads wait on pending pages that *another* GET owns: a prefetch run or,
  more often, a whole reader's multi-MiB demand run, with the page deep inside it.
- The DF80 leads on the current tree: the bandwidth estimate still updates only when the link goes idle, and every
  disk-cache page put still calls statfs (494 ns of a 9.4 µs put).

## Retained changes (zeros3.go, §13g)
1. **Position-priced hedge** (`remoteStore.hedge`, `hedgeDelay`, `remoteRun`; control `remoteHedge`).
   - Scope: a demand read of at most 64 KiB that waits on pages another fill owns. Each fill GET now records its first page,
     send time, first-byte time and bytes arrived.
   - Pricing: the read compares the owner's ETA for its page (bytes still ahead of it at that GET's observed rate) with a
     fresh request (RTT plus the bytes at a fair share of the link). It hedges at once when waiting costs more than that
     plus RTT/2, and waits out a GET due within RTT/4. In between it re-prices; a GET not yet sent is re-priced after 2 ms.
   - Race: the hedge is one ranged GET for the pending pages, and the first valid answer wins. A losing hedge is cancelled.
     A losing fill still publishes, because it owns the pages.
   - Isolation: hedge bytes serve only that read. The caller verifies them like page bytes, and they never enter a cache.
   - Bounds: at most `remoteDemandSlots` hedges in flight. Hedge bytes stay within 1/16 of the other GET bytes plus 1 MiB.
     A closing store sends none.
   - Unmeasured link: the read hedges after 50 ms.
   - Literature: Dean and Barroso's hedged request, priced per request instead of at the p95. Su et al.'s object-store model
     explains why it works: chunks of concurrent requests interleave first-come first-served, so a page deep in a long
     response waits for every byte ahead of it.
2. **Disk-cache space grant** (`remoteDiskCache.takeSpare`): one statfs grants up to an eighth of the space floor
   (≥ 512 KiB), for at most 1 s. Puts spend the grant, so the cache never writes past the measured 2-floor margin.
   - Space and reservation: the strict byte bound and slot reservation are unchanged, and a short filesystem still gives
     back half the cache before skipping a page.
   - Cost: put -3/-0.5/-12% ns (interleaved, pwrite-dominated), one allocation fewer.
3. Stats: `hedges`, `hedge_wins` in RemoteStatsSnapshot (omitempty) and in remoteStatsDelta. Source map shifted, and
   `rgProducerSource` regenerated; the producer sums are unchanged, so no plan-cache entry misses.

## Results (foreground 4 KiB p50/p95/p99 ms pooled, 8 MiB caches; base → candidate [A/A copy of candidate])
HELDOUT_TABLE

Hedge cost (traced final binary, raw/tracef-*, raw/tracei-*): at 80/100, 46 hedges and 38 wins in 557-601 GETs.
Hedges move at most 64 KiB each, about 0.9% of the bytes. At 80/1000, 3 hedges; at 2/1000, 16 (11 won).
GENERIC_LINE

## Rejected or negative (measured)
- **Fixed 50 ms and RTT+2·dev thresholds** (raw/hedge1*): 80/100 p99 321 / 381 ms (base 410). The fixed threshold also
  raised 2/1000 p99 50 → 65 ms by hedging sequential readers about to be served. Spec-only scope (h3) matched the
  owner-agnostic rule; owner-agnostic stays, because the trace puts most long waits on demand runs.
- **Bandwidth estimator.** An oracle estimate fixed at the true link, or 10× wrong, changed nothing beyond A/A in recall,
  verify -deep, or whole reads at either 80 ms regime (raw/bw-oracle*). Examples: recall 80/1000 1.05/1.07/1.04 s;
  verify -deep 1.20/1.26/1.33 s.
  - Why: scans time their windows from their own measured arrival rate (DF80). aheadBytes and pieceBytes clamp to the same
    values across the plausible range.
  - A completion-based or aggregate estimator therefore has at most the oracle's value here. Not built.
- **Range coalescing.** Range reads already cost one GET plus transfer, because the manifest reader plans a crossing range's
  blocks into one prefetch. The clustered lane's second GET is another client request: no exact range is known in
  advance, so coalescing would be speculation. DF80 found speculation cost +22% bytes. Not built.
- **Seeded-page admission** (raw/seed-admission.txt, code/seed_patch.py): 24 MB offloaded, 8 MiB disk cache.
  - Base: a deep verify evicts the 4.8 MB hot set, which then costs 17-20 GETs to refetch.
  - Variant: seeds, and then seeds plus speculative fills, take only free room. The hot set is still refetched (20 GETs).
  - Cause: the verify pass's own demand reads do the evicting. That is DF97's call (IDEAS 1). No TinyLFU: the harm is
    request class, not frequency estimation (as DF96 found).

## Lifecycle and exactness
Unchanged contracts:
- getInto status, Content-Range and length checks;
- remoteFills admission, settlement and close fence;
- stub and sidecar identity, disk-cache naming, CRC and invalidation;
- one-fetch deduplication.

A hedge never acquires, publishes or invalidates a page.

## Tests and qualification (frozen candidate)
- zeros3_df98_test.go:
  - a hedge serves a buried page, and the control (remoteHedge false) waits;
  - a hedge loses to the fill and is cancelled; a failed hedge waits;
  - demand-run owners are hedged; large reads are not;
  - pricing: a page deep in an unanswered GET hedges, the first page waits, a flowing GET's next page is waited out, an
    unsent GET is not hedged;
  - in-flight and byte bounds;
  - no hedge while closing; close during a hedge.
- Mutants killed: slot bound, byte budget, closing check, hedge off, length bound, near-arrival rule, position term.
- FOCUSED_LINE
- Targeted `-race` (DF98, DF88 close/settle/warm/reserve, DF80 readahead/disk bound/demand slots, DF23 disk cache): clean
  (raw/race-df98.txt).
- gofmt, vet, toc_check (55/55) and DF45 producer identity pass.
- Not run by policy: validate.sh lanes (DF97's), authority-race, broad race, root.

## Interface notes for DF97 (integrator)
No verify, proof or plan code changed, and no new range/window API was added. wholePrefetch, seed, scan windows and
remoteFills are used as before. The hedge applies to any small cached demand read, including the verify pass's reads,
but only on pages another GET owns, so a verify reading its own planned runs waits as before. On the combined tree,
regenerate the source map (code/srcmap.py BASE) and `rgProducerSource`.
