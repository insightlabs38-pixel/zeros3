# DF134: keeping what expensive reads produced
Baseline research/next 7d140c33 (engine ed6336f9). Contributor 3 of DF132-DF135. Frozen engine blob 06f0a974.
No format, encoding, stored byte, record or request change; no new file, setting or budget. Both engines read the same store.

## Where reads repeat work (dev store; raw/bound-dev.txt: time saved per KiB held if a read is answered from memory)
| us per KiB, first read | 4 KiB | 16 KiB | 64 KiB | 1 MiB | whole |
|---|---|---|---|---|---|
| CDC / pin | 26 / 94 | 8 / 24 | 3 / 7 | 0.8 / 1.3 | 0 / 0.5 |
| delta depth 1 / 2 | 119 / 222 | 34 / 61 | 12 / 26 | 2 / 4 | 0.8 / 1.3 |
| replayed archive (strong profile) | 1300-3800 | 450-1200 | 270-700 | 80-190 | **67-100** |

- A kept 64 KiB chunk saves about 2 us per KiB. Small reads of deltas are bound by that cache: 32 to 96 MiB of chunks takes hot 4 KiB traces to
  0.4-0.6x, 16 to 48 MiB of programs changes nothing, and moving memory from chunks to programs is 1.1-1.7x slower.
- Whole reads of pins and deltas gain at most 10% from three times the cache: not worth memory.
- Replayed bodies: 4 KiB steps cost ten times the whole read per MB; each 16 KiB window restarted the DEFLATE replay twice.

## What changed (zeros3.go, "served spans", in the 32 MiB window cache)
1. **Spans.** Ranges up to 64 KiB leave 4 KiB blocks, whatever produced them, if that took 40 us per block (first touch, up to 16 KiB, at most an
   eighth of the cache) or 8 us (second touch). Admission is the measured time, not the codec.
2. **Long reads** (whole objects, aligned ranges above 1 MiB) follow the same rule: only the repeat of a read that cost 10 us per KiB is kept, up to
   half the cache. Pins and deltas never get there; replayed archives do.
3. **Read-ahead for replayed bodies.** A request that continues an earlier one decodes 64-256 KiB in one go. Positions are now remembered per place,
   so two readers of one object, or a delta over an archive, are recognised too.

Identity and safety: the key is the journal digest of the manifest (content and namespace revision), never a location or body. A block enters after
its reader ended without error, i.e. after every check of the read path; hits check a CRC-32C; whole objects still end with their SHA-256; blocks
expire after 30 s like cached chunks. Prune, compaction and repack keep blocks of live manifests and drop those of retired ones, which are also
refused later; verify and repair drop all. Proofs, verification and background readers never see them. A read widened to block
bounds that fails is repeated as asked, so a damaged neighbour cannot fail a request.

## Held-out results (8 families fixed in code/corpora.tsv before tuning, run once after the freeze; 4 vCPU; every byte compared)
| in process, new/baseline wall (A/A 0.94-1.06) | default store | | nested store (replayed), one run | |
|---|---|---|---|---|
| hot 4 KiB, 2000 / 20000 places | **0.36 / 0.61** | | 4 KiB steps | **0.38** |
| hot set changes 8 times | **0.62** | | 64 KiB steps | **0.73** |
| hot 1-64 KiB, any offset | **0.55** | | whole objects by popularity | **0.36** |
| mixed | 0.83 | | hot 1-64 KiB / hot 1 MiB | 1.00 / 1.03 |
| one-time 4 KiB, one-time odd ranges, scans, small files | 1.00-1.01 | | one-time 4 KiB / every object once | 0.98 / 0.99 |
| whole objects: popularity / once | 0.97 / 1.06 (A/A 1.03 / 1.06) | | | |

| over HTTP, new vs baseline (2 rounds) | server CPU | p50 | p99 ms | peak RSS MB |
|---|---|---|---|---|
| hot 4 KiB, 1 / 8 clients | 0.73 / 0.70 | 0.79 / 0.74 | 0.92 vs 1.00 / 2.0 vs 2.4 | 112 vs 132 / 116 vs 138 |
| changing hot set, 1 / 8 clients | 0.78 / 0.75 | 0.83 / 0.78 | 1.07 vs 1.19 / 2.1 vs 2.8 | 148 vs 134 / 153 vs 145 |
| mixed, 1 / 8 clients | 0.87 / 0.94 | 0.83 / 0.93 | 1.9 vs 2.3 / 7.9 vs 8.0 | 226 vs 208 / 345 vs 334 |
| one-time 4 KiB, 1 / 8 clients | 1.01 / 1.05 (A/A 1.02 / 0.99) | 1.00 / 1.10 (0.99) | level | 146 vs 135 / 154 vs 149 |

## Costs
- One-time small reads hold 5-11 MB more RSS and gain nothing; at 8 clients their CPU was 5% higher (A/A 1%). A changing hot set holds 8-14 MB more.
- Read-ahead trades many medium waits for few long ones: nested 64 KiB steps p50 17 to 0.07 ms but p90 25 to 57 ms; 4 KiB steps p99 18 to 25 ms.
- The second long read of an expensive object copies it while it is sent; all such copies together stay within the cache budget.

## Measured and not kept
- More or differently split chunk and program memory (above). A quarter instead of an eighth for first touches: same speed, more RSS.
- Eviction weighted by cost: level at 32 MiB, 0.91-0.97x at 6 MiB, inside the A/A spread.
- Widening every first touch to block bounds: nested 0.87x, but one-time odd ranges 1.05x on default stores.
- Keeping long ranges of 64 KiB-1 MiB too: 1.18x on nested hot 1 MiB; the 16 KiB windows already do that.
- **A disposable copy on disk** (modelled from the table, not built). For deltas it would save about 1-2 ms CPU per MB read and cost the object's full size
  again, which the planner already trades as pin against delta. For a replayed archive one whole read pays for writing the copy, but the copy is
  exactly what canonical storage removed: a store with such readers should not canonicalize the object. That is a planner decision (IDEAS 1).

## Interfaces for DF135, and for DF132/DF133
- Every body behind `openServedReaderFor` is covered with no codec work: a new source or compression is admitted by what its reads cost. A slower decoder
  raises the value of spans; a faster one lowers it by itself. Neither owns a key here.
- New bodies that want read-ahead pass `s.readAhead(id, start, end)` to `winRangeReader`, which has a new `ahead` argument (0: as before).
- `xdProgCache.continues` keeps one position per 4 KiB place, not per content. `winShard` has three LRU segments in one array. `WinStats` has Span counters.
- Source map and producer sums are regenerated for this tree; regenerate them on the combined one. Merge points: zeros3.go only near those functions.

## Tests
zeros3_df134_test.go (6 tests: evicting cache with failing neighbours, admission, long reads abandoned/failed/corrupt, purge points and late readers of
retired manifests, read-ahead work bounds, replayed store under concurrent reads and purges). On the frozen engine: suites touching the read caches,
authority, B9, B10, P2 and the DF read paths 442 pass, 0 fail; retire-all 355 pass, and 10 failures, all TestAuthority* tests that the gate runs natively only (they
pass there; the baseline fails the same ten in this mode); GET, range, copy, repair, verify and prune tests of zeros3_test.go 261 pass in each mode. Race
on the new tests, DF50, DF131 windows and P2 concurrency: clean (raw/suites.txt).
Changed fixtures: TestP2_ChunkCacheNeverMasks... asked for one place four times and now finds the span, so it asks for four places (assertions unchanged);
TestDF42ScanAdmission has more cases; TestAuthorityGraphLimits never closed its readers and left process-wide window budget held, which
failed TestDF127ServedLongReads in some orders on the baseline too. Not run, by contract: validate.sh fast and authority.

Commands: corpora by DF127's fetch127.py with code/corpora.tsv; default stores by DF125's s3panel (life, online, `-epochs 8 -keep 8`, baseline binary), nested by
TestDF134Build. `code/lab.sh NAME`, `code/tr.sh STORE TRACES ROUNDS arm...`, `code/httptrace`. The lab file goes to the root as a _test.go, tag df134lab.

## Limits
One host and file system, loopback, seeded synthetic request sequences over authentic release histories: no recorded production trace was available.
Nested rows are one run (popularity: two). Nested stores come from the optional profile. raw/http-dev-earlier.txt and raw/bound-dev.txt predate the freeze.
