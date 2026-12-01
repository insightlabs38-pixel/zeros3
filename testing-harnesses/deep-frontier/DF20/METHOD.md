# DF20 method

## Harnesses (`zeros3_df20_linux_test.go`, `zeros3_df20_test.go`)

All write-path measurements go through the real signed S3 server
(`NewServer` + `httptest`) with the client in the same process. Every run
reads back every acknowledged key. Rows are JSONL (`ZEROS3_DF20_OUT`).

- **TestDF20Ingest**: one workload shape × client count. Shapes over the dev
  histories: `small` (1,275 tar members of the newest grep tar, 12.6 MiB),
  `medium` (24 releases under distinct keys, 171 MiB), `history` (the same
  24 releases as overwrites of 3 keys, per-key order kept), `repeat`
  (`medium` twice), `large` (each family concatenated, 3 objects of 0.9–106
  MiB). `ZEROS3_DF20_PART_MIB=8` uploads objects above 8 MiB as multipart.
  Rows report wall, process CPU, per-request p50/p95/p99, `/proc/self/io`,
  allocation, VmHWM.
- **TestDF20Lifecycle**: families arrive staggered (family f gets release i
  in epoch 4f+i), so in most epochs only one or two families change. After
  each epoch's PUTs a background policy runs; at the end history is pruned
  to 2 archived versions per key, one maintenance pass runs, the store is
  deep-verified and every retained version is read back and matched to an
  acknowledged release. Each phase (put, maint, optimize, place, prune,
  restart) is a row with CPU, wall, I/O and allocation after it.
- **TestDF20DiskFull**: fills a 48 MiB tmpfs with distinct releases.
- Unit and differential tests: shard readiness after online compaction,
  `MinBenefit` selection, multipart completion equivalence (single PUT vs
  three part splits, with and without reuse), the span cursor.

## Accounting

Physical bytes written are `write_bytes − cancelled_write_bytes` from
`/proc/self/io`: page-cache dirtying attributed to the process, so a page
re-dirtied after an fsync counts again, and bytes of files deleted before
writeback are cancelled. `wchar` is not used: it includes the in-process
client's socket writes (about 1× logical). Allocation is `st_blocks × 512`
over the store tree. "Mean" and "peak" allocation are taken after the last
phase of every epoch (time-weighted storage while histories arrive).
Lifecycle write amplification = physical bytes written / logical bytes
acknowledged, over ingest, compression, optimization, placement, prune and
the final maintenance pass.

Policies (`ZEROS3_DF20_POLICY`): `raw`, `compress` (online maintenance with
raw compression every epoch), `eager` (whole-store `AuthorityOptimize` +
placement every epoch), `scoped` (optimize only changed families), `settle`
(compress every epoch; optimize a family 2 epochs after its last release),
`settleraw` (settle without compression), `deferred` (compress every
epoch, one optimization at the end), `lazy` (one optimization at the end,
nothing before). The optimizer policy is DF15's delta-only archive policy
(`df15DeltaPolicy`, apply). Placement is `full` (the DF3–DF19 archive
placement) or `incremental` (`MinBenefit` 0.25).

## CPU attribution

`attribute.py` reads `go tool pprof -traces` and charges each sample to the
first stage matching a frame from the leaf upward (sha256, md5, cdc,
deflate, fsync, socket, file write/read, fs metadata, http, ...). Samples
whose stack contains the harness client (signing, payload hash, ETag check,
HTTP transport) are charged to `client` and excluded from server shares.

## Staging

1. Small controls (mime family only) for every policy, to check exactness
   and catch failures before full runs; the shard readiness defect surfaced
   at the second optimize-and-place epoch.
2. Dev screen: all policies, full placement; then incremental placement
   for the policies whose placement repeats.
3. Foreground matrix once (16 cells), then CPU profiles of 5 cells, then
   multipart A/B (3 interleaved reps per cell, same binary).
4. One frozen held-out confirmation (FROZEN.md).

## Prior work used

The P1A/P1B/P1C ingest pipeline and durability model (segments, group
commit, publication proofs), FB-05 budgeted maintenance and its raw-pack
screen (`maintScreenRaw`), FB-10 proven multipart adoption, FB-15 exact
incremental liveness, DF3–DF19 archive placement and the DF15 delta policy,
DF19 run receipts. The cost-benefit rule follows log-structured cleaning:
Rosenblum and Ousterhout, *The Design and Implementation of a
Log-Structured File System*, SOSP 1991 (cost-benefit segment cleaning);
the same threshold idea appears in restic's `prune --max-unused` and in
LSM compaction trade-offs (O'Neil et al., *The Log-Structured Merge-Tree*,
Acta Informatica 1996; Dong et al., *Optimizing Space Amplification in
RocksDB*, CIDR 2017). Chunk-boundary re-synchronization relies on the
content-defined property of Gear-hash CDC (Xia et al., *FastCDC*, USENIX
ATC 2016): a cut depends only on bytes since the chunk start.

## Completion matrix

| Item | Status | Evidence |
| --- | --- | --- |
| A. Foreground profile, 5 shapes × 1/4/16 clients, multipart | PASS (16/16 cells) | `raw/ingest-dev.txt`, `raw/ingest.receipts.jsonl` |
| A. CPU attribution, 5 profiled cells (+1 after reuse) | PASS | `raw/attribution.txt` |
| A. Wall-time fsync attribution under strace | NOT RUN | CPU profiles only; fsync wait inferred from small-object latency |
| B. Shared work: multipart part-digest reuse | PASS, small gain | `raw/multipart-ab.txt`, rule 7 |
| B. Incremental planner (reuse candidates across passes) | NOT RUN | the memo only skips unchanged stores; settle/scoped used instead |
| C. Background policies (8) and placement (2) on dev | PASS (all runs exact) | `raw/lifecycle-dev.txt`, `raw/screen*.receipts.jsonl` |
| C. Interrupted epoch, restart, deep verify | PASS | rule 8, `raw/confirm-interrupt.jsonl` |
| D. Lifecycle write amplification incl. prune and maintenance | PASS | `raw/lifecycle-*.txt` |
| E. Disk full, refusal, reserve, reclaim | PASS | `raw/diskfull.jsonl` |
| E. Memory-pressure injection, slow storage, S3 bandwidth | NOT RUN | — |
| Frozen held-out confirmation | 7 of 8 rule groups PASS, rule 6 FAIL | `raw/confirm-verdict.txt` |
| Qualification: full suite, vet, single-file build, race | PASS with the 6 documented baseline failures | `raw/qualification-summary.txt` |
| Early control failure (before the shard fix) | FAIL, kept | `raw/screen-failed-prefix.jsonl`, first `raw/screen.receipts.jsonl` rows |
