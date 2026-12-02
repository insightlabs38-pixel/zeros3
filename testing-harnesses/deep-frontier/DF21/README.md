# DF21 · Native locator integration, physical layout and compaction

**Verdict.** DF18's fingerprint runs are now the ordinary locator for large
stores, and benefit-screened incremental placement is now the default
after optimization. Both changes are native engine code, measured
natively. Small stores are unchanged: below 1 Mi records every level stays
resident. Small-pack consolidation failed its frozen allocation rule and
is opt-in only. Bounded-delay settling passed but remains a harness
policy. [Method](METHOD.md) · [Frozen rules](FROZEN.md) · [Reproduce](REPRODUCE.md) · [Raw](raw/)

## Integrated locator: 33.9M records, DF18's fixture, same host class

| | Native (DF18 receipts) | DF18 prototype | DF21 engine (measured) |
| --- | ---: | ---: | ---: |
| Resident B/record | 54.5 | 5.0 | **2.52** |
| Cold open | 9.69 s | 0.53 s | **0.46 s** |
| First open, no runs: time / bytes written | open only | 33.6 s / 6.2 GB | 12.1 s / 3.93 GB (incl. merges) |
| Positive / absent lookup p50 (warm) | 0.87 / 0.23 µs | 1.44 / 0.45–0.95 µs | 1.55 / 0.83 µs |
| Ingest +4.2M: peak heap | 8.32 GB | 0.70 GB | **0.70 GB** |
| Ingest publish p99 / max | 336 / 611 ms | 25 / 43 ms | 66 / 185 ms |
| Probe per ingest chunk | 0.38 µs | 2.1 µs | 1.27 µs |
| Run bytes written per ingested record | — | 3.3× | **0.94×** |
| 1 GiB cgroup | OOM at ~37M | served 38M | served; 333 MB peak (also under 384 MiB) |

A 4M-record native recalibration matches DF18: open 0.91 s vs 1.06 s,
positive lookup 466 ns vs 699 ns. Lookups stayed exact on every member,
absent digest and near miss. Copy sets, `bestMany`, `primaries` and
verified reads also matched the resident locator. The same held after
reopen, damaged rows, a truncated run, a lost manifest, purge, stale
packs, a crash before rename, and 512 hostile prefixes (9.9 row reads per
lookup; the prototype read all 512). The authentic DF20 corpus produced
identical deduplication with runs active: 2,358 chunks, 275,485,150
stored bytes, including 726,542 bytes of cross-family gnulib duplication.
The whole suite also passed with runs forced on (1,809 passes). Its two
failures were fixed: a test race, and a row cache that every open
allocated. Costs: runs use 58.5 B per row on disk (58% of this
8-byte-payload fixture; 0.05% of 126 KiB chunks). Lookups cost about 2×
native, and publish p99 is 2.6× the prototype's because of the clash
probes. During the 32M ingest, 2 of 19.4M reader lookups exceeded 100 ms
(max 310 ms; p99.9 27 µs; GC pauses ≤1.2 ms).
[Scale receipts](raw/scale/summary.txt)

## Layout and compaction (DF20 histories; prune to 2 versions)

Attribution on held-out stores: allocation rounding is 0.5–0.9% and record
framing about 0.6%. Under full placement, the real loss is dead data the
50%-live online threshold never reclaims: 1.32 MB, 25% of the final store.
Placement writes scale with the store, not the change.

| Held-out (caniuse, sed), frozen run | writes | final alloc | bg CPU | files per whole GET |
| --- | ---: | ---: | ---: | ---: |
| Incremental default (arm I) / full | **0.85–0.86×** | **0.75×** | 0.97–0.99× | 1.61× |
| + consolidation (arm C) / full | 0.89× | 0.86× | 0.97–0.99× | 1.23× |
| Bounded-delay settle (D=3) | mean storage **0.56×** deferred; CPU **0.32×** eager | | | |

15 of 17 frozen checks passed. The two failures are consolidation's
allocation cost (C/I 1.148× vs ≤1.05). Merged packs mix release epochs, so
pruning leaves them partly dead. Arrival-ordered packs are dropped whole.
Every lane deep-verified and read back exactly.
[Verdict](raw/life/confirm-verdict.txt) · [Lanes](raw/life/lifecycle-summary.txt)

Remote (a request model over strace-traced reads, not an S3 measurement):
whole-object reads make 14–58 small `pread`s, which coalesce at gap 0 into
2.2–3.7 ranged GETs. Modeled first-byte-bound latency is flat (about 30 ms
p50 with 8-way fan-out). The incremental default costs more GETs (3.50 vs
2.17) and HDD seeks (p95 33 vs 24 ms). [Model](raw/remote-model.txt)

## Qualification and dispositions

The full root suite passed at 0774063: 1,814 top-level PASS, 215 SKIP,
0 FAIL. The six documented baseline failures and B9 were repaired, not
exempted. RepWire now follows the kind registry. DF10/DF11 report SKIP
without their pinned fixtures and PASS with them. RX14 writes the coherent
watermark pair FB-J2 requires. B9 links its fixture with the pinned
toolchain. Source maps were regenerated. [Dispositions](raw/a0b-dispositions.txt)
Also run: go vet, the stdlib-only single-file build, run-file fuzzing
(192,361 executions), and race on the locator, pack and maintenance paths.
Race: `go test -race -run '^(TestDF21Locator|TestFB03_Loc|TestDF18Runs|TestPackCompression|TestRepack|TestCompactLive|TestShard|TestFB03_Maint|TestDF20Multipart|TestDF21Consolidate)'` ok in 196.8 s, 0 DATA RACE reports.

- **Integrated:** runs, binding, fallback, purge, repair, the row cache,
  background spill and merge, and the bounded open-time build. Benefit-
  screened placement is the default (`-finalize-min-benefit 0` restores a
  full rewrite). `ZEROS3_LOCATOR_RESIDENT` exists only for A/B control.
- **Opt-in:** `-finalize-consolidate N`, a demonstrated trade (fewer files
  per read, more retained allocation). DF14's `-locator-generation/-tags/
  -ordinals` research flags remain and are superseded by runs.
- **Harness-only:** bounded-delay settle (the engine has no optimization
  scheduler). **Not run:** a real remote backend, HDD media, hot/cold and
  per-base-family pack grouping, and a native 33.9M rerun (DF18 receipts
  and the 4M recalibration are used instead).

## Handoffs

- **DF22 (remote/replication):** open is O(runs), not O(packs). At 34M,
  open reads 42 MB of run sections against 1.8 GB of pack indexes. The read
  path must coalesce contiguous preads into one ranged GET and fan GETs
  out. Pack objects should stay at or above 1 MiB, or the incremental
  default's small arrival packs will dominate request counts.
- **Planner:** schedule bounded-delay settling (D=3). Group packs by prune
  cohort, not just by key, before any consolidation.
- **Codec:** none new. **Recovery:** runs rebuild from pack indexes, and
  run-repair receipts exist only for the forced-runs suite and tests.
- **Risks:** run lookups cost about 2× resident ones. Publish clash probes
  scale with the run count. 2 rare reader stalls over 100 ms were observed
  at 32M ingest.

