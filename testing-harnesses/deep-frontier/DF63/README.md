# DF63 · Global chunk locator: lookup, runs, construction

**Source:** `research/next` 9e8b6d6d (DF62 close); incumbent engine `zeros3.go` 898d1b10…. **Final engine:** `zeros3.go` e1378436….
The host is a 4 vCPU Xeon @2.1 GHz Firecracker guest (2 MiB L2 per core, 260 MiB shared L3) running Go 1.27.0. It has no CPU PMU, so
cache and TLB causes below are inferred from profiles, working-set sweeps and disassembly, not counted. Every A/B alternates the incumbent,
the candidate and an identical copy of the incumbent (A/A). The fixtures are native stores built by the pack builder: `r2m` is 2M records
(1 run plus resident levels) and `r16m` is 16M records (3 runs after merges). Lookups ran with a warm page cache unless marked cold.

## Cost map (incumbent)
- **Resident build** (`buildLocIndexF`): 145–167 ns/record. About 65% is pdqsort over 52 B records in 4096 groups (the comparator copies
  both records by value). About 25% is the serial in-place permutation into those groups. Native reload at 400k records spent ~55% of its
  CPU here (DF62 D62-L).
- **Run lookups** (≥1 Mi records): a negative lookup costs two dependent misses per run (`tbl` then `fps`), ~0.5 µs over 3 runs at 16M.
  A positive one adds a `pread` and a row-cache lookup under a per-set mutex: 1.5–2 µs at 16M, where syscalls were 29% and the
  mutex 9% of CPU. Single-key lookups are ~45 µs when the page cache is cold (disk-bound).
- **Publish** (`addRecords`): one unbatched clash probe per record (`best`), then the settle merges.
- **Run merge**: 270–330 ns/row. Each row allocated 64 B because `runCursor.read`'s buffer escaped through `io.ReadFull`, about 1 GB of
  garbage per 16M rows.

## Changes (no format change; run files, pack indexes and answers identical)
- **Group sort:** `groupLocRecs` groups by 8 leading bits (256 write streams), then `sortLocGroup` buckets each group again in cache by
  about log2(size) further bits and insertion-sorts with `cmpLocRec` through pointers. Records sharing all 64 leading bits (copies of one
  chunk) fall back to a comparison sort, so no input is quadratic. Groups are sorted in parallel in finer blocks.
- **Mapped run rows:** run rows are mapped read-only with `MADV_RANDOM` (`locRun.mapRows`), so a row read is a load instead of a `pread`.
  - A fault (file cut short under the mapping) is caught with `debug.SetPanicOnFault` and recover, and becomes the existing damage path:
    the run answers from a level rebuilt from its packs' indexes.
  - The mapping is released by `runtime.AddCleanup` when the run is collected, like its descriptor.
  - Each row is still CRC-checked, position-checked and full-digest compared.
  - The 4 MiB set-associative row cache, its mutexes and `ZEROS3_LOCATOR_ROW_CACHE_KIB` are removed. `pread` remains if mmap fails.
- **Batched run spans:** `bestMany` reads all bucket bounds of a batch, then scans their fingerprints (`locRun.spanN`). A bucket of up
  to 32 rows is scanned without branching (SETB in the disassembly).
- **Batched publish probes:** `addRecords` probes clashes with `bestMany`, in entry order, against the same snapshot.
- **Run merge:** the cursor's row buffer is part of the cursor, and run-local pack numbers come from a slice instead of a map.

## Results (medians of alternating runs; raw/)
| lane | candidate / incumbent | A/A |
|---|---|---|
| native reload, 400k records (`TestDF62Native`) | CPU 0.60, wall 0.68, heap unchanged | 1.00 |
| `TestLocatorScale` 5M build | 1.09–1.14 s vs 1.40–1.51 s | – |
| r16m positive: `best` / `bestMany` / 4 readers | 0.63 / 0.49 / 0.44 | 1.06 / 0.96 / 1.01 |
| r2m positive: `best` / `bestMany` / 4 readers | 0.68 / 0.57 / 0.59 | 1.04 / 0.96 / 0.97 |
| r16m negative, 1M probes: `best` / `bestMany` | 0.91 / 0.46 | 1.02 / 0.82 |
| r16m 30% hits: `best` / `bestMany` | 0.69 / 0.77 | 0.96 / 1.04 |
| publish 16 × 4096 records onto r16m / r2m | 0.82 / 1.07 (noise band) | 1.10 / 1.14 |
| run merge, 16M rows | CPU 0.81, allocation 1.07 GB → 44 MB | – |
| cold positive (run files evicted) | 35–48 µs vs 42–53 µs (disk-bound, equal) | – |

The bestMany negative median (0.46) is against an incumbent median of 548 ns that the A/A copy put at 452 ns. Against the A/A copy it is
0.56, and the earlier 200k-probe set gave 0.62. Resident bytes/record are unchanged (56.0 B/digest at 5M). Run levels lose the shared 4 MiB
cache. Touched row pages now appear in process RSS as clean file pages (IDEAS D63-M).

## Audit and literature
- **dot LR3-001** (merged tags/run selectors) was revalidated and not adopted. The live engine holds few runs, and LR3 would double the
  run's resident bytes.
- **MA4-003** applies only to the opt-in DF14 builder.
- **MA4-001** (reuse of the cursor row buffer) is already integrated, though the buffer still escaped: fixed here.
- **D62-L** (repeat check folded into the sort) was rejected and **D62-H** handed to pack/index (IDEAS).
- **Literature:** the two-level sort is an MSD radix / American-flag sort with an insertion-sort cutoff. The lockstep spans apply
  memory-level parallelism as in F3-LOC-07's `findN`.

## Book application (perf-book c880e39)
- **§8.5 (DTLB):** with 4096 streams the grouping pass made one random 52 B swap per record into far-apart pages. With 256 streams it is
  1.3–1.5× faster, and the second level stays within L1/L2 (§8.2, §3.6).
- **§10.2 (arithmetic instead of branches):** fingerprint counting without branches.
- **§8.3 (allocation):** the escaped cursor buffer.
- **Chapter 13 and §13.6:** the row cache's per-lookup mutex writes made reads write shared lines. Removing it took 4-reader positive
  lookups from 591 to 260 ns.
- **§2.1 and §2.7:** every lane alternated with an A/A copy. Noisy lanes were rerun with more probes, not cited from one run.

## Qualification (raw/qual.txt, qual-root.txt, static.txt)
- `validate.sh fast` PASS. Strict root-qualify PASS: 2138 pass, 256 skip, 0 unexpected. `TestDF63Native` is in the skip policy.
- `-race` over the DF63/62/21/18, FB03, Locator_, P1A, P1C, Seal, Pack_ and Seg tests: 0 races. The same families (plus Verify,
  Repack, Compact and DF14) pass with runs forced on (`ZEROS3_LOCATOR_RESIDENT=512`). Index-scale at 5M passes.
- New tests: `TestDF63GroupLocRecs` (sort parity on uniform input, copies, 0–64-bit shared prefixes and small sizes) and
  `TestDF63LocatorRunTruncatedUnderMapping` (fault → exact answers from the rebuilt level).
- Fuzz was not rerun, because no parser changed. Static: gofmt, vet, imports unchanged, standalone linux amd64/arm64, reproducible
  build, source/test maps, `rgProducerSource` regenerated (producer sums unchanged), identity of 8 commits with no trailers.

## Reproduce
- **Micro:** `go test -run '^$' -bench 'DF63' .` (`ZEROS3_DF63_N`). Run `-bench DF63Build` at `GOMAXPROCS=1` and 4.
- **Native:** build a store with `ZEROS3_DF63_STORE=<dir> ZEROS3_DF63_BUILD=<packs>:<records>:<size> go test -run TestDF63Native .`
  (r16m = 2000:8000:64), then probe the same dir (`ZEROS3_DF63_PROBES`, `ZEROS3_DF63_COLD=1`, `ZEROS3_DF63_MERGE=1`).
- **Incumbent:** copy `zeros3_df63_bench_test.go` into a worktree at 9e8b6d6d. Reload: `TestDF62Native` (DF62 README).
