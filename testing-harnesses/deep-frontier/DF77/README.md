# DF77 · Compact namespace: suffix apply, page lookup, LIST creation time

**Baseline:** `research/next` df6dafb73 (DF75_DF76_INTEGRATED). **Candidate:** see STATE.md. 4 vCPU Firecracker guest,
no PMU: wall clock, allocations, pprof, `-S` listings. Generation format unchanged (no rebuild, old builds unaffected).

## Cost map before changes (raw/profile.txt)
Checkpointed open of a 40k-PUT store with a 20k-frame suffix: journal apply 46% of open samples. Inside it,
`objApplyCK` 22% (all of it `objFindCK`: a table `get`, then a full `decodeObject` only to learn `existed`), history
lookups 14%. 196 of ~200 generation pages were read, CRC-checked and fully validated on demand, although adoption's
`nsGen.check` had just read and validated every one of them and dropped them (D69-N: 3.2 µs/suffix frame). Warm lookup
(`get`): restart binary search and rebuilding every prefix-compressed key of the in-run scan.
The rest of the open is the locator/pack inventory (~26%) and segments (~27%, incl. DF75 shared-view unit reads): out of scope.

## Literature → design
LevelDB `block_builder.cc`/`block.cc` and RocksDB `block.h` use the same row format (shared/unshared/value varints,
restart array) as nsPage. What transferred: RocksDB's seek compares against the target without rebuilding keys where it
can (prefix-optimized seek); here the in-run scan keeps the common prefix length m of the previous key with the target
and decides from each row's `shared` alone (book Ch. 9: no copy on the loop's dependency chain; only `shared == m` rows
read bytes). Not transferred: separator/shortened index keys and data-block hash indexes (another persistent format for a
warm-only gain; the directory search is ~25% of a lookup); RocksDB's lazy corruption detection (ZeroS3 validates a page
fully before use). Packed-memory arrays / fence-key B-trees: overlay insertion and the bulk map are ~5–10% of apply here, not the lever.

## Changes (zeros3.go §7a and the replay apply)
1. `nsGen.check` seeds the page cache with the pages it reads and validates, within the cache byte budget
   (`ZEROS3_NS_PAGE_CACHE_MIB`, default 32 MiB): adoption, suffix replay and first lookups no longer re-read them.
2. `objApplyCK` uses `objExistsCK` (overlays, then table row presence) instead of decoding the row: payloads were
   validated at adoption and every later page read passes CRC + structure, so presence is visibility.
3. `nsPage.find` scans without materializing keys (above). Bytewise order, framing checks and results unchanged.

## Results (raw/)
- Checkpointed open, 6 interleaved runs × 7 (A/A 0.98–1.05): 2k suffix 40.5 → 37.3 ms (0.92), 20k suffix 97.0 → 84.1
  ms (0.87); on-demand page reads 196 → 0; allocations −11% / −16%. 20-frame suffix and full replay unchanged (noise).
- Warm lookup component (`BenchmarkDF77Find`, same binary): hit 0.85×, miss 0.79× (~650 → ~520–575 ns).
- Memory: a seeded open keeps all checked pages (≤ cache budget; 3.2 MB here) where a 20-frame suffix kept 31 pages.
- Floor: apply now spends most of its time in the journal decode and history lists it must build; the open is
  locator/segment bound. A whole-open gain is bounded by those.

## Rejected (evidence)
- Namespace-resident LastModified (D57-L/D66-L/D68-L): LIST must surface a manifest that fails verification
  (`TestDF68ListObjectsV2ManifestError`); a row-carried time would answer from a projection without that proof.
- Coalesced manifest reads for LIST (raw/list-batch-negative.txt): in segments each manifest follows its own chunks, so
  key-order neighbours are not byte neighbours; with a 4 KiB gap a 100-key LIST was 2.4× slower (447 KB/op read); with a
  256 B gap runs never formed and the lookup pass cost +20%. Per-row read+SHA (~27% + ~10% of a 1000-key LIST) stays.
- 8-byte word `nsCmpBS` (raw/find-bench.txt): combined loads confirmed, hit +5% / miss −7%, inside noise.
- Batching suffix applies by page / deferring counts to `endBulk`: after (1)–(3) a repeated page costs a cache hit, and
  deferred counts would need a second pipeline with the same ordering rules; not worth it.

## Tests
`zeros3_df77_test.go`: checkpoint + suffix (overwrites with history, deletes, absent deletes, re-creations, one hot key,
long and non-ASCII keys) equals full replay with exact bucket counts under cache budgets 0, 1 and 32 MiB; page `find`
vs the materializing reference on random pages, plus `FuzzDF77PageFind`. `TestNamespaceGenerationOpensLazily` now checks
the seeded lookup (0 reads) and, with the cache cleared, the on-demand one (1 read). Receipts in raw/tests.txt.
Harness: `zeros3_df77_bench_test.go` (`ZEROS3_DF77_STORE`, after `TestDF69Build` and `zeros3 namespace-checkpoint`).
