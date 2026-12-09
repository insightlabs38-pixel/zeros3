# DF62 · Per-pack indexes: construction, representation, loading

**Source:** `research/next` c4525522 (DF61 close); incumbent engine `zeros3.go` 8068e977…. **Final engine:** `zeros3.go` 898d1b10….
Host: 4 vCPU Xeon @2.1 GHz Firecracker guest, Go 1.27.0, no CPU PMU (no `cpu` event source; not pursued). Evidence: Go CPU/heap
profiles and disassembly, rusage CPU, `runtime/metrics` heap sampling, VmHWM, `strace -c`. A/B runs alternate binaries with an A/A copy.

## Cost map (incumbent)
A pack index is a 52 B row per record, CRC-checked, with a footer. It is parsed (1) by `packIndexWorker.load` on every default open
(`reloadPacks`, with no locator runs below 1M records) and in run builds, and (2) by `readPackLayout` (`statPackFile`/`loadPackFile`)
in seal and publish verification, maintenance and verify. Nothing of the index is retained: the locator keeps its own records (DF63).
- `readPackLayout` repeat check uses a `map[[32]byte]`: 140–410 ns and ~140 B of transient heap per record (32k–1M records, raw/ab-c1.txt).
- Worker load: 51–170 ns/record. The profile and disassembly attribute ~37% to building the 52 B locator record and 17% to
  `last = *e`. Both are whole-struct vector reloads of fields written byte-wise just before, which is a store-forwarding stall
  (inferred, since there is no PMU). Most of the rest is cache/TLB misses in a 12 B/slot open-addressing table.
- Segment seal (`verifyPackExact`, 32k × 1 KiB): `statPackFile` 26% of time; the index is parsed, re-encoded and re-read: 8.5 MB transient.
- Many small packs (2000 × 64 records): 44 µs CPU per pack, 34% syscalls. Each pack was opened three times per load, because the
  footer hint pass ran twice (`locRunSet.loadState`, then again in `loadPackInventoryAfter`). Each `os.Open` also made a failing
  `epoll_ctl` and about 4 `fcntl` calls.

## Changes (no format change; persistent bytes identical)
- Slab scan (`scanPackLayout`, dot MA2-001 revalidated): CRC and decode from `bufio.Peek` slabs. The preset rule keeps
  first/last codec and length as scalars instead of copying entries. `locRec.set` writes worker records in place.
- `packDigestSet` replaces both repeat checks (map and slot table). Pass 1 sets one bit per digest in a 16–32 bit/record bitmap
  and marks bits it finds already set. Pass 2 compares exactly the digests on marked bits. The check is exact, and linear even
  when every digest shares its prefix (the old linear probing was quadratic there). A repeat is now reported after the scan's
  structural checks, so the error text can differ only for packs with several defects.
- `verifyPackExact` validates the file's index in its own scan and compares it with the writer's entries row by row (no copy,
  no re-encode, no second index read). Header and footer are still compared whole; the proof comment is updated.
- One footer hint pass per load (`hintPackRecords`). `openPackMode` uses `syscall.Open` + `os.NewFile`, so regular files skip
  poller registration (the engine is Linux-only already). Source map line numbers and `rgProducerSource` regenerated.

## Results (medians; raw/*.txt)
| lane | CPU | wall | alloc | other |
|---|---|---|---|---|
| worker load, 1k/32k/262k/1M records (micro) | 0.65/0.47/0.41/0.48 | | 1M: 16.9→3.2 MB | A/A 0.96–1.19 |
| `statPackFile` same sizes | 0.57/0.37/0.28/0.29 | | 1M: 143→68 MB | |
| `verifyPackExact` 32k × 1 KiB | 0.59 | | 8.5→0.59 MB | A/A 1.03 |
| native reload, 400k records, 5 packs | 0.83 | 0.78 | 0.90 | heap peak 0.95, post-GC 1.00, A/A ≤1.08 |
| same under GOMEMLIMIT=96MiB | 0.82 | 0.82 | 0.90 | heap peak 0.98 |
| native reload, 2000 packs × 64 | 0.73 | 0.80 | 0.93 (mallocs 0.74) | opens/pack 3→2, fcntl 12→2, epoll_ctl 3→0 |
| PUT 60k × 1 KiB with seals (integration) | 0.97 | 1.01 | | A/A 1.01: savings are small next to SHA-256 and fsync |
Retained memory and on-disk bytes do not change. The remaining reload cost is the locator sort and group (DF63, IDEAS D62-L).
Full `OpenStore` CPU is dominated by namespace replay, so its open lane did not move.

## Audit and literature
dot MA2-001 was integrated in adapted form. Measured alone it was 0.59–0.66×. The larger gains here come from the stall and
repeat-set work it did not address. MA4-003 (ordinal spill merge) belongs to the opt-in global ordinal locator, so it goes to DF63.
LR2-001 (Elias–Fano offsets) is a reused negative. DF61's D61-I (39 B index row) is rejected (IDEAS D62-I). The two-pass
filter follows the Bloom-filter prefilter idea, kept exact by a second pass instead of accepting false positives.

## Book application (perf-book c880e39)
§3.8 (LSU, store-to-load forwarding): explains the hot `MOVUPS` after byte-wise field stores. The fix writes fields in place.
§8.2 "use appropriate containers / access data sequentially": a bitmap that stays in cache plus a sequential exact pass replaces
random probes into a table of digests. §8.3 and §8.5: avoid per-verify materialization; the 16× smaller table cuts DTLB/L2 misses.
§2.1 and §2.7 (noise, active benchmarking): every lane was alternated with an A/A copy, and each gain is explained by a profile
or a syscall count rather than reported bare. Chapter 13: load parallelism is unchanged (bounded `maintWorkers`). The many-pack
lane is syscall-bound, not CPU-parallel-bound.

## Qualification (final engine 898d1b10…; raw/qual.txt, qual-root.txt, static.txt)
- `validate.sh fast` PASS. Strict root-qualify PASS: 2,136 pass, 255 skip, 0 unexpected. It covers the DF40 pre-feature and
  authority old-binary tests, DF52/DF61 format and upgrade, P1A exact-verify bit flips (every index/footer bit), and the P1C crash
  matrix. Attempt 1 failed the strict gate only on two unexpected skips: the env-gated DF62 harness tests, now in the skip policy.
- `-race` over the DF62, FB03, Locator_, P1A, P1C, DF21, DF52, DF61, Seal and Pack_ tests: PASS, 0 races.
- Fuzz: `FuzzDF62IndexParsers` 120 s (247k execs), `FuzzDF52PackLayout` 60 s, `FuzzDF23ReadIndex` 60 s: PASS.
- `TestDF62IndexParsers` compares `readPackLayout` and the worker (default and 104/163 B buffers) with an independent reference
  parser: equal prefixes and set tags, repeats across slab boundaries, and truncation.
- Static: gofmt, vet, imports unchanged, standalone linux amd64/arm64, reproducible build, source/test maps (line numbers
  regenerated), `rgProducerSource` regenerated (producer sums unchanged), commit identity.

## Reproduce
`ZEROS3_DF62_COSTMAP=1 ZEROS3_DF62_N=<n> [ZEROS3_DF62_SIZE=<b>] go test -run TestDF62CostMap -v .` gives the per-phase cost map.
`go test -run '^$' -bench 'DF62' .` (`ZEROS3_DF62_N`) runs the micro lanes. For the native lanes, build with
`ZEROS3_DF62_STORE=<dir> ZEROS3_DF62_BUILD=<objects>:<size>|packs:<packs>:<records> go test -run TestDF62Native .`, then measure with
`ZEROS3_DF62_OPEN=open|reload`. For the incumbent, copy `zeros3_df62_bench_test.go` into a worktree at c4525522.
