# DF70 · Object reconstruction: scheduling, buffering and delivery of resolved objects

**Source:** `research/next` 12935983 (DF67_DF68_INTEGRATED). Host: 4 vCPU Xeon @2.1 GHz Firecracker guest, SHA-NI, no CPU PMU
(`/sys/bus/event_source/devices` has no `cpu`), so causes come from pprof, process CPU (`getrusage`) and controlled switches. Go 1.27.0.
Fixtures (`df70Fixture`): two families of four edited 4 MiB versions (`authVersion`: overwrites, insertions, a deletion), random
(`auth4m`) or text (`authtxt4m`) bodies, migrated to authority deltas (6 of 8 admitted) and reclaimed; `cdc4m` keeps chunk lists
(repacked, compressed). Reads go through `openObjectReader`, the serving path; the chunk cache is on (default).

## Cost map (baseline; raw/profile-*.txt, raw/ab-*.txt)
- **CDC reads** are already pipelined (`pipeReader`, 3 workers above 4 MiB) and verification-bound: a 4 KiB range verifies a whole
  chunk (~80 µs, SHA-256 of the chunk); planning, run coalescing and buffers are a few percent. No reconstruction overhead worth taking.
- **Authority whole reads** (4 MiB delta, one client): 4.4 ms wall, 5.4 ms CPU. The end-to-end object SHA-256 in `authObjReader`
  is 3.0–3.4 ms of it (0.70 ns/B measured on this host); `xdExecShared` + base pieces ~1.1 ms. Base pieces are store chunk-cache hits.
- **The cost above the floor was the piece prefetch.** `prefetchPieces` started one goroutine per base piece, ~60 per 4 MiB read,
  although every piece was a chunk-cache hit (a pointer and an LRU insert). Waking idle Ps for that work cost ~1.2 ms CPU per read
  (`futex`, `startm`, `findRunnable`, `wakep`) and made wall *worse* than prefetch off (4.4 vs 4.1 ms).
  Book §13.1 (effective CPU = CPU − overhead − spin) and §13.4 (task granularity) describe exactly this; no PMU needed to see it.

## Change (no format, wire, verification, cache-admission or error change)
- `prefetchPieces` takes a piece the store chunk cache holds **inline** (same `sharedHits`, trace event and `keepPiece` as the worker
  would do) and starts workers only for real reads. Those workers no longer probe the chunk cache a second time
  (`readPieceVia` / `readPieceSpanVia`, `probe=false`), so cache hit/miss counters and adaptation see one look per piece as before.
- `authObjReader` allocates its SHA-256 accumulator only for whole reads (dot MA45-001 revalidated: a range never used it).

## Results (raw/ab-summary.txt; median of 3 interleaved base/candidate rounds, same host, same binaries' fixtures)
| read | wall | CPU |
|---|---|---|
| auth4m whole, 1 client | 4.55 → 4.45 ms (0.98) | 5.57 → 4.77 ms (**0.86**) |
| authtxt4m whole, 1 client | 4.25 → 3.65 ms (**0.86**) | 5.09 → 3.82 ms (**0.75**) |
| auth whole, 4 clients | 0.99 / 1.02 | 0.99 / 1.02 (prefetch is gated off above GOMAXPROCS/2 active reads) |
| auth r64k / r1m (random offsets) | **0.59–0.64 / 0.55–0.75** | — |
| auth r4k | 0.82 / 0.99 | — |
| cdc4m (untouched path, A/A band) | 0.95–1.02 | — |
Allocations −3 to −37 per read; bytes read, verification and pieces fetched are unchanged (asserted by `TestDF70PrefetchCachedPieces`).

## Negative and assessed (IDEAS.md)
- **Async whole-object digest** (hash on a second goroutine, 3 × 256 KiB rotating buffers, mismatch still reported in place of
  io.EOF): −17% wall on auth4m but +15% CPU, +512 KiB allocated per read, SHA-256 0.17× slower cross-core; text wall mixed. Dropped.
- **D64-W** (`packWindows` per-window opens): the windows are opt-in (`ZEROS3_PACK_WINDOWS=1`), off on every default path. Not taken.
- **D60-P** (multipart completion verification): `multipartReader` reads parts through DF64's serving handles, not this reader. Out of scope.
- Removing the end-to-end digest when frame digests exist would change verification semantics. Not pursued.

## Qualification
- `TestDF70PrefetchCachedPieces`: whole and ranged authority reads with prefetch on vs off give identical bytes, identical piece
  accounting and identical chunk-cache hit/miss deltas; a mutation that re-probes the cache in workers fails it.
- Focused lanes (raw/qual-focused.txt, raw/qual-race.txt): authority native suite, DF50 serving-cache tags, DF29/36/42 served delta
  reads, P8 piece LRU, B8–B10, G1, FB03, producer identity; `-race` over DF70, DF50 and served authority reads. `validate.sh fast`
  (raw/validate-fast.txt). Source map and `rgProducerSource` regenerated; producer sums unchanged.
- No parser, format or durable path changed, so no fuzz rerun and no full authority/authority-race lane (DF64's three open race
  failures are on paths this change does not touch).

## Reproduce
`go test -run '^$' -bench 'DF70Read' -benchtime 200x .`; `ZEROS3_DF70_PAR=1|4 ZEROS3_DF70_FIX=auth4m,authtxt4m go test -run '^$'
-bench DF70Par -benchtime 300x .` (reports `cpu-ns/op`). Build the baseline binary from 12935983 plus `zeros3_df70_bench_test.go`.
