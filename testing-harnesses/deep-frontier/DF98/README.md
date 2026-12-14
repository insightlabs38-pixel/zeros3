# DF98 · Remote I/O, range scheduling and cache economics (pair-2 contributor)

**Baseline:** research/next e2a62797 (DF95_DF96_INTEGRATED), shared with DF97. **Candidate:** b72f88b4. Host: 4 vCPU,
15 GiB, Go 1.27.0, no PMU.
**Lab** (code/): signed `zeros3 serve` on loopback behind DF80's netproxy shaper, DF55's loadgen; lane.sh restores a
snapshot per run, screen.sh interleaves variants, pooled.py pools ops over reps. Sets: dev h55b (62 MB, 3 remote packs,
32 MB), held-out c98 (code/mkset98.py: 41 MB, 3 packs, 21 MB). Regimes: unshaped, 2/1000, 80/100, 80/1000 (ms/Mbit).
Caches: default and 8+8 MiB (below the working set). An A/A copy of the candidate runs interleaved in every confirmation.

## Cost map (raw/costmap*, raw/trace-*, raw/tracef-*)
- **Scans and reads are at the wire floor.** Recall, tier move and verify -deep take 1.0-1.3 s at 80/1000 and 3.2-3.6 s
  at 80/100 for 32 MB. Point reads cost 1 RTT; range reads 1 RTT plus transfer; clustered reads 1.83 GETs per 8-read
  cluster. With caches below the working set, verify -deep fetches 64 MB for 32 MB; that refetch order is DF97's.
- **Foreground tail beside whole readers** (mixed lane, 8 MiB caches): 4 KiB p99 410 ms at 80/100, against 90 ms
  isolated. A lab-only trace (code/trace_patch.py) of every remote read of 64 KiB or less rules out the fan-out slot
  (demand slot wait p95 0). Slow reads wait on pending pages deep inside a GET that someone else owns: a prefetch run,
  or more often a whole reader's multi-MiB demand run.
- **DF80 leads, still present.** bw is sampled only when the link idles (continuous load never updates it; point reads
  never fill a sample). Every disk-cache page put calls statfs (494 ns of ~9.5 µs).

## Retained changes (zeros3.go, §13g)
1. **Position-priced hedge** (`remoteStore.hedge`, `hedgeDelay`, `remoteRun`; control `remoteHedge`), for a demand read
   of 64 KiB or less that waits on pages another fill owns. Each fill GET records its first page, send time, first-byte
   time and bytes arrived.
   - **Pricing.** A flowing owner is priced at its own observed rate. An unanswered owner is priced as one RTT after
     hand-out plus the bytes ahead at the per-flow rate; with no rate, it is re-checked until late. The read
     hedges at once when that ETA exceeds a fresh request (RTT plus bytes at the per-flow rate) by max(RTT/2, 20 ms), and
     an owner unanswered after max(1.5 RTT, RTT + 20 ms) is always hedged. It waits out a GET due within RTT/4 and
     otherwise re-prices. The 20 ms floor keeps fast links from hedging on scheduling jitter.
   - **Race.** One ranged GET; the first valid answer wins. A losing hedge is cancelled. A losing fill still publishes
     (it owns the pages). Hedge bytes serve only that read, are verified by the caller, and never enter a cache.
   - **Bounds.** At most `remoteDemandSlots` hedges in flight; hedge bytes at most 1/16 of other GET bytes plus 1 MiB;
     none while closing.
   - Dean and Barroso's hedged request, priced per request, not at the p95. Su et al.: stores interleave responses chunk
     by chunk, so a page deep in a long response waits for everything ahead of it.
2. **Per-flow completion rate** (`remoteLink.flow`, `sampleFlow`): bytes over the time from response headers to last
   byte, for each GET of 64 KiB or more, so TTFB is excluded. It is a fair share, not capacity, so concurrent GETs cannot
   double-count the link, and it updates while the link stays busy. Only hedge pricing reads it; aheadBytes, pieceBytes,
   gapBytes and the scan windows keep bw (see the oracle below).
3. **Disk-cache space grant** (`remoteDiskCache.takeSpare`): one statfs grants ≤ 1/8 of the space floor (≥ 512 KiB) for
   ≤ 1 s; puts spend it and never write below the measured 2-floor margin. Byte bound and slot reservation unchanged.
   Put −3/−0.5/−12% ns in three interleaved pairs (pwrite dominates), one allocation fewer. Stats: `hedges`, `hedge_wins`.

## Results (raw/confirm-*): candidate d9308297, foreground 4 KiB, mixed lane, 8 MiB caches, 3 reps × 300 ops pooled
| set | regime | p95 ms: base → cand [A/A] | p99 ms: base → cand [A/A] | mean ms | GETs |
|---|---|---|---|---|---|
| c98 (held out) | 80/100 | 123.0 → 116.7 [114.0] | 314.5 → 236.1 [208.2] | 33.2 → 30.9 [29.8] | 493 → 470 |
| c98 | 80/1000 | 91.5 → 90.3 [91.8] | 108.7 → 115.3 [112.6] | 23.3 → 24.9 [24.7] | 812 → 815 |
| c98 | 2/1000 | 25.6 → 25.5 [27.6] | 46.2 → 42.2 [38.8] | 6.9 → 7.1 [7.2] | 2471 → 2330 |
| h55b (dev) | 80/100 | 184.3 → 168.2 [162.2] | 355.8 → 337.3 [314.2] | 47.2 → 45.1 [47.3] | 569 → 599 |
| h55b | 80/1000 | 99.8 → 97.3 [95.8] | 136.9 → 132.0 [124.2] | 32.5 → 31.4 [31.5] | 1118 → 1115 |
| h55b | 2/1000 | 32.0 → 35.8 [35.0] | 52.8 → 56.2 [57.7] | 9.1 → 9.9 [9.5] | 2722 → 2765 |

At 80/100 both candidate copies beat base on both sets (smaller on h55b); 80/1000 and 2/1000 are within A/A spread.
- **Frozen engine** b72f88b4 (zeros3.go blob 9b95855a) = d9308297 plus two rules, each within A/A of it. (1) A late
  unanswered owner is always hedged (from a surviving mutant; c98 80/100 p99 285 / 236 / A/A 248 ms; isolated GETs and
  verify equal; raw/stallfix-ab*). (2) The 20 ms minimum gain: without it a loaded 1 ms loopback hedged a sequential
  reader's own read-ahead, failing TestDF80Readahead/sequential 11/80 (baseline 0/80, frozen 0/80;
  raw/readahead-load.txt). At 80 ms the rules are arithmetically unchanged; 2/1000 is within A/A (raw/mingain-ab.jsonl).
- **Other lanes** (recall, verify -deep, whole, sparse, clustered, range, warm restart; unshaped, 80/1000, 80/100) are
  within A/A on both sets, e.g. recall 80/100 2.24 → 2.23 s, verify -deep 80/1000 0.89 → 0.91 [0.92] s. Soft spot:
  h55b whole reads at 80/100 mean 343 → 356 [358] ms (c98 280 → 282 [282]).
- **Cost.** Isolated point/clustered reads: one extra GET per run (109 → 110, 306 → 307); mixed-lane bytes and GETs within
  A/A. Hedges won 20/20 and 38/46 in traced earlier candidates at 80/100; d9308297 traced 6 hedges, 4 won.

## Rejected or negative (measured)
- **Fixed 50 ms and RTT+2·deviation thresholds** (raw/hedge1*): 80/100 p99 321 and 381 ms (base 410); the fixed delay
  also raised 2/1000 p99 50 → 65 ms.
- **First candidate's 50 ms fallback while bw was unknown:** c98 80/100 p99 205 ms (base 324), but 28 extra GETs on 109
  isolated point reads, all lost (raw/confirm1-c98-superseded.jsonl). Replaced by the lateness rule and the per-flow rate.
- **Better aggregate estimator for prefetch sizing.** An oracle at the true link, or 10× wrong, changed nothing beyond A/A
  in recall, verify -deep or whole reads at 80 ms (raw/bw-oracle*; recall 80/1000 1.05/1.07/1.04 s): aheadBytes 4 → 16 MiB
  and pieceBytes 8 → 5 MiB have no effect, because scans time windows from their own arrival rate (DF80).
- **Range coalescing.** A range read already costs 1 GET plus transfer (crossing blocks are planned into one prefetch).
  The clustered lane's second GET is a separate client request: no exact range is known; speculation cost DF80 +22% bytes.
- **Seeded-page admission** (raw/seed-admission.txt, code/seed_patch.py): with 24 MB offloaded over an 8 MiB disk cache a
  deep verify evicts the 4.8 MB hot set (17-20 GETs). Seeds, or seeds plus speculative fills, taking only free room still
  refetched 20: the verify pass's own demand reads evict (DF97's call, IDEAS 1). No TinyLFU: request class, not frequency.
- **Lifecycle and exactness.** Unchanged: getInto status/Content-Range/length checks, remoteFills admission/settlement/
close fence, stub and sidecar identity, disk-cache naming/CRC/invalidation, one-fetch deduplication. A hedge never
acquires, publishes or invalidates a page. Verify GETs are unchanged in every confirmation (12 on c98, 14 on h55b).
## Tests and qualification (frozen engine)
- **zeros3_df98_test.go:** buried page hedged (control waits); losing hedge cancelled; failed hedge waits; demand owners
  hedge, large reads do not; pricing (estimate, none, flow rate, late, flowing near/far, fast-link floor); in-flight and
  byte bounds; no hedge while closing; close during a hedge.
- **Mutants** (raw/mutants.txt): all killed: slot bound, byte budget, closing check, hedge off, length bound,
  near-arrival rule, position term, lateness, stall re-check, flow minimum, flow unused, minimum gain. The no-estimate
  mutant is equivalent after the stall rule.
- **Focused regression** on the frozen engine: every test in the remote-touching files (DF22/23/26/31/33/36/38/40/52/55,
  F8/F12/F14, DF80/87/88/98) plus DF45 producer identity, 135 tests (raw/regression-selection.txt). Native 121 pass /
  14 skip / 0 fail; ZEROS3_G1_RETIRE_ALL=1 121/14/0 (raw/regression-focus-*.txt). An earlier run, beside a concurrent
  retire-all run, failed TestDF80Readahead; that was the jitter hedge above, fixed and rechecked under load.
- **Targeted `-race`** (DF98; DF88 close/settle/warm/reserve; DF80 readahead/disk bound/demand slots; DF23 disk cache):
  clean (raw/race-df98.txt). gofmt, vet, toc_check (55/55, 40/40), DF45 producer identity pass. Not run, by policy:
  validate.sh lanes (DF97's), authority-race, broad race, root.

**Interface notes for DF97 (integrator).** No verify, proof or plan code changed; no range/window API added; wholePrefetch,
seed, scan windows and remoteFills are used as before. The hedge applies to any small cached demand read, only on pages
another GET owns. On the combined tree regenerate the source map (`python3 code/srcmap.py BASE`) and `rgProducerSource`.
