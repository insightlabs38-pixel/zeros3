# DF131: one execution form for reconstruction graphs
Baseline research/next 16e2c009 (DF126/DF127, engine ca0edac9). Integrator of DF128-DF131 (integration and gates: last section).
No format, encoding, stored byte, record or request change by DF131 itself: both engines read the same store.

## Where reads lost (dev stores: census and work counters of code/, profiles)
- Programs dominate: 56-61% of the CPU of a first read of a deep delta is LZRC decoding of programs, all program work 62-73%.
- The same program existed in up to four forms: 80-byte operations, appended again one by one (windowed), compiled again on the second
  sighting, and three per-request caches for them. A 100 MB depth-2 ELF allocated 4.8 GB.
- That ELF decoded 80 MB of programs of a 36 MB closure: every 4 MiB window draws on units all over the base delta.
- Ranges up to 1 MiB ran on one goroutine: 1 MiB cost 180-250 ms there, five times the whole read's cost per byte.
- A replayed body (gzip, ZIP, zstd, executable) replayed its unit for every request: 5-30 ms for a 4 KiB read, the tenth as the first. A
  window cache for this existed (B9), was off, and was not asked for members of a concat or bases of a delta.

## What changed (zeros3.go)
1. **One lowered program, `xdProg`** (`xdLowerFrame`). Program bytes are validated and lowered in one pass to 10 bytes per operation (14 with
   residuals); literals stay in the decoded buffer. Ranges, windows, long reads, proofs and deep verify all run it. The other forms, two
   of the caches and about 130 lines are gone. Checks are the old decoder's; that decoder is kept in the test as the oracle.
2. **Ranges from 128 KiB of a delta run in windows** (DF127's executor): programs decode in parallel, each base unit is fetched once. A short range is
   one window, reads only the blocks of a restartable pin piece it needs, and walks long uncoded frames in place (DF106).
3. **A long read keeps its base deltas' programs**, at most 48 MiB, out of the 64 MiB all long reads already shared.
4. **One window cache for every replayed body wherever it stands in the graph**, ZN7 containers included; on by default, 32 MiB
   (`ZEROS3_WINDOW_CACHE_MIB=0`: off). Filled by second touches only; neighbouring missing windows are decoded in one call; hits check a CRC.
   Whole reads, proofs, verification and background readers never see it. Every purge point (prune, compaction, repack, verify) drops it.

## Results (4 vCPU; same store; interleaved; every byte compared; raw/). new/baseline, geometric mean over objects
| in process | held-out set 2 (24 objects) | A/A | set 1 (31, without the 157 MB ELF) |
|---|---|---|---|
| 1000 KiB range, first / warm | **0.56 / 0.79** | 0.98 / 1.07 | 0.57 / 0.88 |
| 256 KiB range, first / warm | **0.79 / 0.86** | 1.02 / 1.04 | 0.69 / 0.90 |
| 4 and 64 KiB ranges | 0.96-1.04 | 0.97-1.06 | 0.96-0.99 |
| whole, first / warm | 0.91 / 0.99 | 1.03 / 1.04 | 0.86 / 0.98 |

| over HTTP (raw/server.txt) | baseline | new |
|---|---|---|
| dev, 1 MiB ranges, first: sum / p90 / max ms | 2586 / 56 / 404 | 1043 / 20 / 109 |
| set 2, the same | 492 / 8.9 / 60 | 352 / 5.3 / 23 |
| dev, whole, first: sum ms / CPU ms / slowest | 8782 / 28300 / 2909 | 6256 / 19432 / 1755 |
| dev, 4 readers of whole objects | 116 MB/s | 143-156 MB/s |

| repeated range of a replayed body (raw/touch.txt), ms | first | second | third |
|---|---|---|---|
| held-out tomcat tar.gz (gzip > tar > jars over deltas), 4 KiB: baseline | 9-37 | 11-34 | 10-30 |
| the same, new | 12-40 | 16-45 | **0.04-0.08** |

- Concurrency (raw/conc.txt): one client 2.6x (256 KiB) and 3.1x (1 MiB) the requests; at 4 and 16 clients level to +15%, equal or less CPU.
- **Set 1 failed first.** A kept program held the inflater's fourfold buffer guess: 39 MB for 15, the program cache thrashed, a warm highcharts
  tgz went from 13 to 49 ms. Programs now own exact buffers (14 ms). Set 1 became development data; set 2 was fixed before its fetch and changed nothing.

## Costs
- First byte of a 1 MiB range: 1.25-1.32x of the baseline (it now comes with the whole window); the last byte 0.64-0.90x.
- Peak RSS: dev, with 100 MB depth-2 objects, 222 to 261 MB (one reader), 359 to 417 (four); set 2 level (246 / 248).
- Small requests while one client reads large objects whole: p99 7.7-8.3 ms by round against 5.6-7.2 (baseline and A/A), p50 and p90 level;
  with two such clients level (raw/server.txt).
- The second read of a replayed range decodes whole 16 KiB windows: 1.0-1.7x the first. Then it is a copy.
- 64 KiB warm ranges stay on the old path: in windows they were 1.1x slower.

## Measured and not kept
- A generic graph compiler: after change 1 the executor's own share is under 10%; the rest is codec work (LZRC, DEFLATE search), hashing and copies.
- LZRC decoder tuning: 13 cycles per binary decision, nothing outside the bit chain above 2% (on 25 MB of real programs).
- Block-sparse pin reads in whole reads: 8% faster on one object, level on two, 40% more allocation.
- Sorting the COPYs of a whole frame at once instead of 256: 1.15-1.24x slower warm ranges.

## Interfaces
`xdLowerFrame`, `xdProg.op/find`, `authExecState.run`; `winRangeReader(cache, id, size, off, n, read)` for any body with a digest and a
range reader; `authCtx.windows()` says whether a context may use it. A new generative or grammar source needs a range reader and an id.
**For pricing (DF129):** first-read program cost is unchanged per byte; depth repeats it less than DF127's fit says (80 to 42 MB on the ELF).
A replayed base costs its replay once per window, not per request; the planner still charges every read. Not changed.

## Tests and commands
zeros3_df131_test.go (lowering against the old decoder on real, damaged and fuzzed programs; window runs with failing readers; ZN7 windows, purge,
verification), DF127's window tests also in the short-range mode, DF107's delta over a ZIP. Before integration: 469 focused tests in each mode
(normal, retire-all) and TestAuth*, 0 fail; race on the changed paths clean. Stores: DF125's s3panel (life, online, `-epochs 8 -keep 8`), nested ones by
DF114's TestF39Build (strong). `code/ab.sh STORE KEYS SIZES_KiB N arm...`; lab files go to the root as _test.go, tag df131lab.

## Limits
One host and file system. Strong-profile (nested) stores come from the optional profile. Second-touch admission helps repeats only: a cold
canonical read still costs its replay. ZW1 and ZW2 programs are lowered through the operation list as before. perf-book chapter 8 was read; no new idea rests on it.

## Integration of DF128, DF129 and DF130
- All three diffs were read and merged as delivered; only generated sections and `rgGraph.comp` conflicted (both sides kept: DF128's outside
  references seed the count that decides whether DF129's pending write is charged). Combined engine blob ed6336f9; map and producer sums regenerated once.
- Interaction tests: a packed import plus an upload into a rooted pack, optimized, reclaimed and read while passes run; plan-cache entries whose
  source versions were retired. Group and planner suites on the combined tree: 154 pass, 0 fail in each mode.
- One life-cycle run per arm on set 2 (raw/combined.txt), baseline / combined: maintenance CPU 57.8 / 51.9 s, cold release p99 88 / 57 ms, peak RSS
  1027 / 1010 MB, **store 142.5 / 145.5 MB**. One run: a check that the parts work together, not a claim.

## Final gates (one run each, on a4ea67b8, raw/gate/)
- `validate.sh fast`: **pass**, 2214 pass, 292 skip, 0 fail (205 s).
- `validate.sh authority`: **exit 1, not a clean pass** (999 s). Retire-all lane 2468 pass, 2 fail, 2 skips outside the policy; native lane 114 pass, 0
  fail. The gate was not repeated. No engine change followed; three test files were corrected and checked in a targeted way:
  - TestDF71FencesAndOlderBuilds: an older build opens a new store, which now names DF130's `packroot1`. The fixture keeps pack format 2.
  - Two tests that kill a real import waited for loose files, which an import into a store it creates no longer writes, and skipped. They import
    into an existing empty store again (packed imports are killed in TestDF90RealProcessKillDuringPackedImport).
  - TestP1C_CrashStateModel, "recovery failed": the test's copy of a live store missed a segment created and sealed during the copy, a state no crash
    leaves. The DF127 engine fails it too (1 of 80 runs under load; combined 2 of 80). With the guard closed: 160 of 160.
