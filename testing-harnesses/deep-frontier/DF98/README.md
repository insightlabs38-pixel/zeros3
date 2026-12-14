# DF98 · Remote I/O, range scheduling and cache economics (pair-2 contributor)

**Baseline:** research/next e2a62797 (DF95_DF96_INTEGRATED), shared with DF97. Host: 4 vCPU, 15 GiB, Go 1.27.0, no PMU.

**Lab** (code/): a real signed `zeros3 serve` endpoint on loopback behind DF80's netproxy shaper, driven by DF55's
loadgen. lane.sh restores one snapshot pair per run, screen.sh interleaves variants, and pooled.py pools foreground
operations over reps.
- Sets: dev h55b (62 MB, 3 remote packs, 32 MB). Held-out c98 (code/mkset98.py: 41 MB, 3 packs, 21 MB), fixed before tuning.
- Regimes: unshaped, 2 ms/1 Gbit, 80 ms/100 Mbit, 80 ms/1 Gbit.
- Caches: default, and 8 MiB memory + 8 MiB disk (below the working set).
- An A/A copy of the candidate binary runs interleaved in every confirmation.

## Cost map (raw/costmap*, raw/trace-*, raw/tracef-*)
- **Scans** are at the wire floor: recall, tier move and verify -deep take 1.0-1.3 s at 80/1000 and 3.2-3.6 s at 80/100 for 32 MB.
- **Point reads** cost 1 RTT. Range reads cost 1 RTT plus transfer. Clustered reads cost 1.83 GETs per 8-read cluster.
- **Small caches:** below the working set, verify -deep fetches 64 MB for 32 MB. Its whole pass refetches, and that
  ordering is DF97's.
- **Foreground tail beside whole readers** (mixed lane, 8 MiB caches): 4 KiB p99 was 410 ms at 80/100, against 90 ms isolated.
  - A lab-only trace (code/trace_patch.py) classified every remote read of 64 KiB or less.
  - The demand fan-out slot is not the cause: slot wait p95 is 0.
  - Slow reads wait on pending pages that another GET owns, deep inside it. That GET is a prefetch run, or more often
    a whole reader's multi-MiB demand run.
- **DF80 leads on the current tree:**
  - bw is still sampled only when the link idles. Under continuous load it is never updated, and point reads never fill a sample.
  - Every disk-cache page put calls statfs: 494 ns of a ~9.5 µs put.

## Retained changes (zeros3.go, §13g)
1. **Position-priced hedge** (`remoteStore.hedge`, `hedgeDelay`, `remoteRun`; control `remoteHedge`). Applies to a demand
   read of at most 64 KiB that waits on pages another fill owns.
   - Every fill GET records its first page, its send time, its first-byte time and the bytes arrived so far.
   - **Pricing.** An owning GET that is flowing is priced at its own observed rate. An unanswered GET is priced as one
     RTT after hand-out plus the bytes ahead at a per-flow rate; with no rate yet, it is waited for until it is late
     (1.5 RTT). The page's ETA is compared with a fresh request (RTT plus the bytes at the per-flow rate). The read hedges
     at once when waiting costs more than that plus RTT/2. It waits out a GET due within RTT/4, and otherwise re-prices.
   - **Race and cancellation.** The hedge is one ranged GET, and the first valid answer wins. A losing hedge is cancelled.
     A losing fill still publishes, because it owns the pages. Hedge bytes serve only that read and are verified by the
     caller, and no cache sees them.
   - **Bounds.** At most `remoteDemandSlots` hedges are in flight, and their bytes stay within 1/16 of the other GET bytes
     plus 1 MiB. A closing store sends none.
   - **Literature.** This is Dean and Barroso's hedged request, priced per request instead of at the 95th percentile.
     Su et al. show why it applies: an object store interleaves concurrent responses chunk by chunk, first come first
     served, so a page deep in a long response waits for everything ahead of it.
2. **Per-flow completion rate** (`remoteLink.flow`, `sampleFlow`). The rate is bytes over the time from response headers
   to the last byte, for each GET of 64 KiB or more, so it excludes TTFB.
   - It is a fair share, not aggregate capacity, so concurrent GETs cannot double-count the link.
   - It updates while the link stays busy.
   - Only hedge pricing reads it: aheadBytes, pieceBytes, gapBytes and the scan windows keep bw (see the oracle below).
3. **Disk-cache space grant** (`remoteDiskCache.takeSpare`).
   - One statfs grants up to an eighth of the space floor (at least 512 KiB) for at most 1 s, and puts spend it. The
     cache never writes below the measured 2-floor margin.
   - The strict byte bound and slot reservation are unchanged.
   - Put: −3/−0.5/−12% ns in three interleaved pairs (pwrite dominates), and one allocation fewer.
4. `hedges` and `hedge_wins` are added to RemoteStatsSnapshot (omitempty) and to remoteStatsDelta. The source map and
   `rgProducerSource` are regenerated; producer sums are unchanged, so no plan cache misses.

## Results: final candidate d9308297 (raw/confirm-*). Foreground 4 KiB, mixed lane, 8 MiB caches, 3 reps × 300 ops pooled
| set | regime | p95 ms: base → cand [A/A] | p99 ms: base → cand [A/A] | mean ms | GETs |
|---|---|---|---|---|---|
| c98 (held out) | 80/100 | 123.0 → 116.7 [114.0] | 314.5 → 236.1 [208.2] | 33.2 → 30.9 [29.8] | 493 → 470 |
| c98 | 80/1000 | 91.5 → 90.3 [91.8] | 108.7 → 115.3 [112.6] | 23.3 → 24.9 [24.7] | 812 → 815 |
| c98 | 2/1000 | 25.6 → 25.5 [27.6] | 46.2 → 42.2 [38.8] | 6.9 → 7.1 [7.2] | 2471 → 2330 |
H55B_ROWS

- **Other lanes:** recall, verify -deep, whole, sparse, clustered and range reads, and the warm restart, all stay within
  A/A at unshaped, 80/1000 and 80/100. Examples: recall 80/100 2.24 → 2.23 s; verify -deep 80/1000 0.89 → 0.91 s
  [0.92]; restart warm reads 0 GETs on both.
- **Cost:** isolated point and clustered reads send one extra GET per run (109 → 110, 306 → 307). With caches below the
  working set, bytes and GETs of the mixed lane are within A/A.
- **Hedge counts:** a traced run of an earlier candidate (raw/tracef-*, tracei-*) shows hedges winning 20 of 20 and
  38 of 46 at 80/100. A traced final run sent 6 hedges and won 4.

## Rejected or negative (measured)
- **Fixed 50 ms and RTT+2·deviation thresholds** (raw/hedge1*). 80/100 p99 was 321 and 381 ms (base 410), and the fixed
  threshold raised 2/1000 p99 from 50 to 65 ms.
- **First candidate's 50 ms fallback while bw was unknown.** On held-out c98 it gave 80/100 p99 205 ms (base 324), but it
  added 28 GETs to 109 isolated point reads, every one lost (raw/confirm1-c98-superseded.jsonl). It was replaced by the
  lateness rule and the per-flow rate.
- **A better aggregate estimator for prefetch sizing.** An oracle fixed at the true link, or 10× wrong, changed nothing
  beyond A/A in recall, verify -deep or whole reads at 80/1000 and 80/100 (raw/bw-oracle*). For example, recall 80/1000
  took 1.05/1.07/1.04 s. aheadBytes moves from 4 to 16 MiB and pieceBytes from 8 to 5 MiB with no effect, because scans
  time their windows from their own measured arrival (DF80).
- **Range coalescing.** A range read already costs 1 GET plus transfer, because crossing blocks are planned into one prefetch.
  The clustered lane's second GET belongs to a separate client request, so no exact range is known in advance;
  speculation cost DF80 22% more bytes.
- **Seeded-page admission** (raw/seed-admission.txt, code/seed_patch.py). With 24 MB offloaded over an 8 MiB disk cache,
  a deep verify evicts the 4.8 MB hot set, which costs 17-20 GETs to refetch.
  - Letting seeds, and seeds plus speculative fills, take only free room did not protect it (20 GETs).
  - The verify pass's own demand reads do the evicting, so this is DF97's call (IDEAS 1).
  - TinyLFU was not used: the harm comes from request class, not frequency.

## Lifecycle and exactness
- Unchanged: getInto status, Content-Range and length checks; remoteFills admission, settlement and close fence; stub
  and sidecar identity; disk-cache naming, CRC and invalidation; one-fetch deduplication.
- A hedge never acquires, publishes or invalidates a page.
- A verify reading its own planned runs waits on the frontier page, which is priced as due, so it does not hedge.
  Verify GETs are unchanged in every confirmation.

## Tests and qualification (frozen candidate)
- **zeros3_df98_test.go:**
  - A buried page is served by a hedge, and the control waits.
  - A hedge that loses is cancelled, and a failed hedge leaves the read waiting.
  - Demand-run owners hedge; large reads do not.
  - Pricing, with an estimate, without one, with a flow rate, late GETs, and flowing GETs near and far.
  - The in-flight and byte bounds hold. Nothing is hedged while closing, and close during a hedge is clean.
- **Mutants killed:** slot bound, byte budget, closing check, hedge off, length bound, near-arrival rule, position term
  (killed before the last pricing change; re-run in raw/mutants.txt).
- FOCUSED_LINE
- **Targeted `-race`** (DF98, DF88 close/settle/warm/reserve, DF80 readahead/disk bound/demand slots, DF23 disk cache):
  RACE_LINE
- gofmt, vet, toc_check (55/55) and DF45 producer identity pass.
- Not run, by policy: validate.sh lanes (DF97's), authority-race, broad race, root.

## Interface notes for DF97 (integrator)
- No verify, proof or plan code changed, and no range/window API was added. wholePrefetch, seed, scan windows and
  remoteFills are used as before.
- The hedge applies to any small cached demand read, but only on pages that another GET owns.
- On the combined tree, regenerate the source map (`python3 code/srcmap.py BASE`) and `rgProducerSource`.
