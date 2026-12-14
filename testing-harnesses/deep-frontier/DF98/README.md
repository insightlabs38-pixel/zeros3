# DF98 · Remote I/O, range scheduling and cache economics (pair-2 contributor)

**Baseline:** research/next e2a62797 (DF95_DF96_INTEGRATED), shared with DF97. Host: 4 vCPU, 15 GiB, Go 1.27.0, no PMU.
**Lab** (code/): a real signed `zeros3 serve` endpoint on loopback behind DF80's netproxy shaper, driven by DF55's loadgen.
lane.sh restores one snapshot pair per run, screen.sh interleaves variants, and pooled.py pools foreground operations
over reps. Sets: dev h55b (62 MB, 3 remote packs, 32 MB) and held-out c98 (code/mkset98.py: 41 MB, 3 packs, 21 MB),
fixed before tuning. Regimes: unshaped, 2 ms/1 Gbit, 80 ms/100 Mbit, 80 ms/1 Gbit. Caches: default, and 8 MiB memory
plus 8 MiB disk (below the working set). An A/A copy of the candidate runs interleaved in every confirmation.

## Cost map (raw/costmap*, raw/trace-*, raw/tracef-*)
- **Scans and reads are at the wire floor.** Recall, tier move and verify -deep take 1.0-1.3 s at 80/1000 and 3.2-3.6 s
  at 80/100 for 32 MB. Point reads cost 1 RTT; range reads 1 RTT plus transfer; clustered reads 1.83 GETs per 8-read
  cluster. With caches below the working set, verify -deep fetches 64 MB for 32 MB; that refetch order is DF97's.
- **Foreground tail beside whole readers** (mixed lane, 8 MiB caches): 4 KiB p99 410 ms at 80/100, against 90 ms
  isolated. A lab-only trace (code/trace_patch.py) of every remote read of 64 KiB or less rules out the fan-out slot
  (demand slot wait p95 0). Slow reads wait on pending pages deep inside a GET that someone else owns: a prefetch run,
  or more often a whole reader's multi-MiB demand run.
- **DF80 leads on the current tree.** The bandwidth estimate (bw) is sampled only when the link idles, so continuous
  load never updates it and point reads never fill a sample. Every disk-cache page put calls statfs (494 ns of ~9.5 µs).

## Retained changes (zeros3.go, §13g)
1. **Position-priced hedge** (`remoteStore.hedge`, `hedgeDelay`, `remoteRun`; control `remoteHedge`), for a demand read
   of 64 KiB or less that waits on pages another fill owns. Each fill GET records its first page, send time, first-byte
   time and bytes arrived.
   - **Pricing.** A flowing owner is priced at its own observed rate. An unanswered owner is priced as one RTT after
     hand-out plus the bytes ahead at the per-flow rate; with no rate, it is re-checked until late (1.5 RTT). The read
     hedges at once when that ETA exceeds a fresh request (RTT plus bytes at the per-flow rate) plus RTT/2, and a GET
     still unanswered at 1.5 RTT is always hedged. It waits out a GET due within RTT/4 and otherwise re-prices.
   - **Race.** One ranged GET; the first valid answer wins. A losing hedge is cancelled. A losing fill still publishes
     (it owns the pages). Hedge bytes serve only that read, are verified by the caller, and never enter a cache.
   - **Bounds.** At most `remoteDemandSlots` hedges in flight; hedge bytes at most 1/16 of other GET bytes plus 1 MiB;
     none while closing.
   - **Literature.** Dean and Barroso's hedged request, priced per request rather than at the 95th percentile. Su et
     al.'s model explains the gain: object stores interleave concurrent responses chunk by chunk, first come first
     served, so a page deep in a long response waits for everything ahead of it.
2. **Per-flow completion rate** (`remoteLink.flow`, `sampleFlow`): bytes over the time from response headers to last
   byte, for each GET of 64 KiB or more, so TTFB is excluded. It is a fair share, not capacity, so concurrent GETs cannot
   double-count the link, and it updates while the link stays busy. Only hedge pricing reads it; aheadBytes, pieceBytes,
   gapBytes and the scan windows keep bw (see the oracle below).
3. **Disk-cache space grant** (`remoteDiskCache.takeSpare`). One statfs grants at most an eighth of the space floor
   (minimum 512 KiB) for at most 1 s, and puts spend it; the cache never writes below the measured 2-floor margin. The
   strict byte bound and slot reservation are unchanged. Put: −3/−0.5/−12% ns in three interleaved pairs (pwrite
   dominates); one allocation fewer.
4. `hedges` and `hedge_wins` added to RemoteStatsSnapshot (omitempty) and remoteStatsDelta. Source map and
   `rgProducerSource` regenerated; producer sums unchanged, so the plan cache does not miss.

## Results (raw/confirm-*): candidate d9308297, foreground 4 KiB, mixed lane, 8 MiB caches, 3 reps × 300 ops pooled
| set | regime | p95 ms: base → cand [A/A] | p99 ms: base → cand [A/A] | mean ms | GETs |
|---|---|---|---|---|---|
| c98 (held out) | 80/100 | 123.0 → 116.7 [114.0] | 314.5 → 236.1 [208.2] | 33.2 → 30.9 [29.8] | 493 → 470 |
| c98 | 80/1000 | 91.5 → 90.3 [91.8] | 108.7 → 115.3 [112.6] | 23.3 → 24.9 [24.7] | 812 → 815 |
| c98 | 2/1000 | 25.6 → 25.5 [27.6] | 46.2 → 42.2 [38.8] | 6.9 → 7.1 [7.2] | 2471 → 2330 |
| h55b (dev) | 80/100 | 184.3 → 168.2 [162.2] | 355.8 → 337.3 [314.2] | 47.2 → 45.1 [47.3] | 569 → 599 |
| h55b | 80/1000 | 99.8 → 97.3 [95.8] | 136.9 → 132.0 [124.2] | 32.5 → 31.4 [31.5] | 1118 → 1115 |
| h55b | 2/1000 | 32.0 → 35.8 [35.0] | 52.8 → 56.2 [57.7] | 9.1 → 9.9 [9.5] | 2722 → 2765 |

- **Reading the table.** At 80/100 both candidate copies beat base in p95 and p99 on both sets; the effect is smaller on
  h55b. At 80/1000 and 2/1000 the differences are within the A/A spread.
- **Frozen engine** f11fcc63a (zeros3.go blob b6189bb9) = d9308297 plus the "unanswered at 1.5 RTT is always hedged"
  rule, which a surviving mutant exposed. An interleaved new / d9308297 / A/A run on c98 is within A/A
  (raw/stallfix-ab*): 80/100 mixed p99 285 / 236 / 248 ms; isolated GETs equal (110, 307); verify -deep equal.
- **Other lanes** stay within A/A on both sets at unshaped, 80/1000 and 80/100: recall, verify -deep, whole, sparse,
  clustered and range reads, and warm restart. For example, recall 80/100 2.24 → 2.23 s; verify -deep 80/1000
  0.89 → 0.91 s [0.92]; warm restart 0 GETs on both. Soft spot: h55b whole reads at 80/100 mean 343 → 356 ms [358];
  c98 280 → 282 [282].
- **Cost.** Isolated point and clustered reads send one extra GET per run (109 → 110, 306 → 307). Mixed-lane bytes and
  GETs are within A/A. Traced earlier candidates won 20 of 20 and 38 of 46 hedges at 80/100; the final engine traced
  6 hedges, 4 won.

## Rejected or negative (measured)
- **Fixed 50 ms and RTT+2·deviation thresholds** (raw/hedge1*): 80/100 p99 321 and 381 ms (base 410); the fixed delay
  also raised 2/1000 p99 50 → 65 ms.
- **First candidate's 50 ms fallback while bw was unknown:** c98 80/100 p99 205 ms (base 324), but 28 extra GETs on 109
  isolated point reads, all lost (raw/confirm1-c98-superseded.jsonl). Replaced by the lateness rule and the per-flow rate.
- **Better aggregate estimator for prefetch sizing.** An oracle fixed at the true link, or 10× wrong, changed nothing
  beyond A/A in recall, verify -deep or whole reads at 80/1000 and 80/100 (raw/bw-oracle*); for example, recall 80/1000
  1.05/1.07/1.04 s. aheadBytes moves 4 → 16 MiB and pieceBytes 8 → 5 MiB with no effect, because scans time their
  windows from their own arrival rate (DF80).
- **Range coalescing.** A range read already costs 1 GET plus transfer, since its crossing blocks are planned into one
  prefetch. The clustered lane's second GET belongs to a separate client request, so no exact range is known; DF80
  measured speculation at +22% bytes.
- **Seeded-page admission** (raw/seed-admission.txt, code/seed_patch.py). With 24 MB offloaded and an 8 MiB disk cache, a
  deep verify evicts the 4.8 MB hot set (17-20 GETs to refetch). Letting seeds, then seeds plus speculative fills, take
  only free room still refetched 20 GETs: the verify pass's own demand reads do the evicting, which is DF97's call
  (IDEAS 1). No TinyLFU: the harm comes from request class, not frequency.

## Lifecycle and exactness
Unchanged: getInto status, Content-Range and length checks; remoteFills admission, settlement and close fence; stub and
sidecar identity; disk-cache naming, CRC and invalidation; one-fetch deduplication. A hedge never acquires, publishes
or invalidates a page. Verify GETs are unchanged in every confirmation (12 on c98, 14 on h55b).

## Tests and qualification (frozen engine)
- **zeros3_df98_test.go.** Buried page served by a hedge, and the control waits. A losing hedge is cancelled; a failed
  hedge waits. Demand-run owners hedge; large reads do not. Pricing with an estimate, without one, with a flow rate,
  late GETs, and flowing GETs near and far. In-flight and byte bounds. No hedge while closing; close during a hedge.
- **Mutants** (raw/mutants.txt): all killed: slot bound, byte budget, closing check, hedge off, length bound,
  near-arrival rule, position term, lateness, stall re-check, flow minimum, flow unused. The no-estimate mutant is
  equivalent after the stall rule.
- FOCUSED_LINE
- **Targeted `-race`** (DF98; DF88 close/settle/warm/reserve; DF80 readahead, disk bound, demand slots; DF23 disk
  cache): clean (raw/race-df98.txt). gofmt, vet, toc_check (55/55, 40/40) and DF45 producer identity pass.
- Not run, by policy: validate.sh lanes (DF97's), authority-race, broad race, root.

## Interface notes for DF97 (integrator)
No verify, proof or plan code changed, and no range/window API was added. wholePrefetch, seed, scan windows and
remoteFills are used as before. The hedge applies to any small cached demand read, but only on pages another GET owns.
On the combined tree, regenerate the source map (`python3 code/srcmap.py BASE`) and `rgProducerSource`.
