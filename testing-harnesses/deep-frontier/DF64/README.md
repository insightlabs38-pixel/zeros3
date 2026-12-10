# DF64 · Local packed-record reads: I/O, data movement, verification

**Source:** `research/next` ed7845db (DF63 close); incumbent engine `zeros3.go` e1378436…; Q2 baseline DF59 `dbfb305b…`.
**Final engine:** `zeros3.go` 72712a95… (source map and `rgProducerSource` regenerated; producer sums unchanged). Host: 4 vCPU Xeon @2.1 GHz Firecracker guest with SHA-NI and no CPU PMU, so cache and
coherence causes are inferred from profiles and controlled experiments, not counted. Go 1.27.0. The fixtures are native stores
(`df64Fixture`): n objects are PUT, repacked with compression, and each chunk's primary copy is pre-resolved. Random bodies stay
raw, text bodies become DEFLATE, and `blk` bodies become restartable 16 KiB-block records. The chunk cache is off unless stated.

## Cost map (incumbent; raw/cost-map.txt, raw/micro.txt, raw/cold.txt)
- **Warm reads are bound by verification.** A 1 KiB raw record read through the run reader costs 1.3 µs: SHA-256 ~0.85 µs (69%) and one
  `pread` ~0.33 µs. A `pread` costs ~0.47 µs fixed plus 0.05 ns/B (20 GB/s), against ~0.5 ns/B for SHA-256 and more for inflate.
  DEFLATE records (16 KiB text, 61 µs) and block spans (84 µs per 4 KiB span) are 50–80% inflate, which is codec scope.
- **Native 4 KiB GET handler:** the local reader is 27% of `ServeHTTP` CPU (SHA 20%, `pread` 4%). Run planning, headers and buffers
  are ~3%. SigV4 is 25%.
- **Descriptor routes.** GET runs, manifests and LIST already borrow descriptors from the store cache. `casRead` (h = nil) opens and
  closes per record: 3.0 µs vs 1.3–1.6 µs for a 1 KiB record, and equal at ≥64 KiB. Serving callers that still took that route: sync
  chunk download, bulk fetch (one open per record of the batch), multipart reassembly, and uncached block spans (2 opens per span).
- **Concurrency.** Four readers of 1 KiB records scale 2.2× (4× at 16 KiB). The raw `pread`+SHA primitive scales 3.3×, and a shared
  descriptor costs about the same as a private one. The rest is the descriptor cache's lock: get and put are ~15% of CPU,
  `procyield`/`lockSlow` included. Holding the descriptor across reads is the upper bound for any cache redesign: −20% at 1 KiB and
  ~9% of a parallel 1 KiB `GetObject`.
- **Cold reads** (packs evicted with `FADV_DONTNEED` on our own files): random 1 KiB reads move 1.25 pages per record (the touched
  pages only, ~34 µs p50, disk-bound). Sparse sequential reads get kernel readahead. There is no read amplification to fix.

## Changes (no format, wire, error-text or verification change)
- **Uncached block spans** (`readPackedSpan`) do both reads (table, then covered blocks) through one descriptor borrowed from the store
  cache, with `fds` = nil falling back to one private open. Per span: opens 2 → 0, allocs 18 → 10, time unchanged because the span
  is inflate-bound (raw/ab-span.txt). This revalidates dot MA5-001 through the cache.
- **Serving per-record reads** (sync chunk download, bulk fetch, multipart reassembly) read packed copies through a serving
  `packHandles` (`casReadOrVirtualH`, `multipartReader.h`). A 1 KiB record drops from 3.0 to 1.6 µs, about −47%. Every copy is still
  header-checked and SHA-256-verified, and copy selection and fallback (`casReadH`) are unchanged. Verification and maintenance
  still open files themselves.
- **Bounded serving handles:** a fds-mode `packHandles` holds at most `packHandleSlots` (8) descriptors and returns the oldest. Before
  this, a LIST page or bulk batch held one per distinct pack until close, beyond the cache bound.
- **Descriptor cache hit** (dot MA6-005): skip the LRU relink when the entry is already first. Neutral within the A/A band:
  parallel 1 KiB run 0.95 vs A/A 0.97 (raw/ab-warm-summary.txt).

## Negative findings (IDEAS.md)
- A raw `pread` on the held descriptor (bypassing the os.File refcount) made no measurable difference, so it was reverted.
- Coalescing gaps cannot pay above ~9 KB of gap. Below that it saves ≤0.47 µs against ≥0.85 µs of hashing per record.
- `mmap` record reads were rejected on contract grounds. Bytes served from a mapping could differ from the bytes verified, if the file
  changed in place between hashing and sending.
- A lock-free descriptor cache is bounded at ~9% of parallel tiny GETs, which is not worth the eviction/unlink risk now (D64-L).

## Cumulative DF59 → DF64 (raw/cumulative*.txt; `TestDF64Cumulative`, same file in a DF59 worktree, 5 + 8 alternations)
Medians as DF64/DF59, with the DF59 A/A copy in brackets. PUT CPU 0.97 (0.97). Bytes after PUT 0.995, after repack 1.000.
Repack CPU 1.03 (1.01). Reopen CPU 1.01 (1.05). Lookup positive 0.95, negative 1.00 (1.05). GET CPU: small 0.95 (1.00), mid 1.00
(0.96), large 246 vs 246 ms over 8 alternations. DF60–63 gains are larger in their own lanes (their READMEs); on this mixed 81 MB
workload with 8k chunks the integrated engine is equal to DF59 within noise, with no regression.

## Book (perf-book c880e39) and audit
- **§2.6–2.7:** every claim is an alternating A/B with an A/A copy. The SHA- and `pread`-bound split comes from cheap
  discriminating probes (raw `pread` sizes, shared vs own fd), not from one benchmark.
- **§8.4 (bandwidth):** copying from the page cache at 20 GB/s is not the bottleneck, so neither copy avoidance nor `mmap` pays.
- **§13.2 and §13.6 (true sharing):** the cache lock and LRU line are written by every reader, so the relink skip and the hold upper bound.
- **dot audit:** MA5-001 and MA6-005 revalidated and adopted. LR87 (more slots per worker) and LR4 (SIEVE) not reopened: no handle-miss
  problem was measured. D62-O: a raw open is ~1 µs of the 1.5 µs an open+close costs, now avoided on the serving routes above.

## Qualification (Q2 for DF60–DF64 together, final engine 72712a95…)
- `validate.sh fast` PASS. **Strict root-qualify** PASS: 2140 pass + 258 policy skip, all 2398 run fresh. Against the DF59 Q2 baseline
  (2130 + 251), no existing test changed status. The new DF60–64 tests are listed in raw/qual-root.txt. Two env-gated DF64 rows
  were added to the skip policy, and the baseline and costs were refreshed.
- **Authority** (raw/authority/, all fresh): hook lane 2031 + 247 and native lane 109 + 11 PASS. Attempt 1 failed only the two new
  DF64 layout tests under the hook, which are now `g1CDCSpecific(t, "layout")` (raw/authority-attempt1/).
- **Authority-race:** the hook lane had 3 failures in 2278 tests (2028 + 247), and the native race lane passed 109 + 11.
  Same-batch race binaries reproduced all three failures with the same signature on the incumbents (raw/flakes, flake.sh):
  - `TestB4InFlightPutAcrossPass`: DF59 5/40, DF63 7/40, DF64 6/40.
  - `TestFB03_ConcurrentSinksLinearizable` (line 541, on the unchanged `casReadExcluding` path): DF59 3/20, DF63 10/20, DF64 3/20.
  - `TestP3_RepackCrashPointsWithPipelinedStaging`, the Q60-1 heap fault: at GOGC=5, DF59 3/6 and DF64 2/6.

  All three were acknowledged as prior failures (raw/ack-authority-race.tsv, as in DF59). One rerun of only the failed tests passed
  all three: authority-race PASS, 2031 + 247 and 109 + 11.
- **Q1 during development:** the new `TestDF64SpanDescriptor` covers exact span bytes, descriptor borrow and return, and refusal of a
  damaged block. `TestDF64HandlesBounded` covers the held-descriptor bound and release. `-race` passed over DF64, FB03
  descriptor-cache, B5 span and DF23 remote-span tests. No parser changed, so fuzzing was not rerun.
- **Static** (raw/static.txt): gofmt, vet, imports unchanged, no module requirements, standalone linux amd64/arm64, reproducible
  build, source and test maps, `rgProducerSource` regenerated (producer sums unchanged), and commit identity
  (insightlabs38-pixel, no trailers).

## Reproduce
- `go test -run '^$' -bench DF64Read -benchtime 200000x .`, with fixtures from `ZEROS3_DF64_FIX=raw1k,raw16k,txt16k,raw64k,blk64k`
  and `ZEROS3_DF64_HOLD=1` for the hold bound.
- `ZEROS3_DF64_COLD=raw1k,raw16k,txt16k [ZEROS3_DF64_OBJS=40000] go test -run TestDF64Cold -v .`
- `ZEROS3_DF64_CUM=1 go test -run TestDF64Cumulative -v .` (copy the file into a worktree at 9fae41d3 for DF59).
- `go run code/pread_size.go <pack>` and `go run code/pread_scaling.go <pack>`.
