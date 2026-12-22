# Immutable digest ownership in pipelined ingest

DF125 source `acf2bf82de896654b4f975ba9620f85de9106e7e`, engine `ced17be5`; independent candidate `dd0f5cbe39bec655d5f8c9aff8afdfaecc3279b5`. The previous per-chunk hex strings are replaced with slices of a private, immutable string owned by each bounded pipeline batch. `strings.Builder` is never retained or reused, and neither recycled input bytes nor digest buffers are borrowed. Chunk boundaries, digest calculation, write/sink order, failure behavior and persisted bytes remain unchanged. An escaping slice can retain its batch backing string, bounded by the existing batch's chunk count rather than object size; ordinary serial ingest is untouched.

Actual local Store PUT, verified manifest and readback, same host Go 1.27, three rotated rounds. Warm duplicate object medians:

| Shape | Chunks | Elapsed stock → candidate | Allocated B | Allocations |
|---|---:|---:|---:|---:|
| 1 MiB random | 16 | 3.33 → 3.52 ms | 599896 → 599896 | 113 → 113 |
| 16 MiB random | 250 | 24.14 → 23.30 ms | 3274688 → 3258784 | 706 → 228 |
| 32 MiB random | 495 | 47.36 → 48.19 ms | 4897840 → 4866480 | 1286 → 343 |
| 16 MiB mixed | 164 | 23.92 → 24.18 ms | 4044376 → 4033800 | 542 → 236 |

First PUT also reduces allocation count at 16–32 MiB; timing varied, including a 311 ms candidate outlier. Accept for fewer allocation calls with nearly unchanged bytes and no meaningful repeat latency regression; not a throughput or resident-memory claim. Independent object and exact ordered chunk list digests matched across every arm and all readbacks. Native suite checks serial/pipeline equivalence over sizes, stream reader types, error, cancellation, repeated chunks, concurrent writes and restart. Further qualification receipts below. No new configuration or format.

Reproduce: apply `changes.patch` to the exact pinned source; copy the two code/ lab Go files to root; `go test -c -tags backloglab -o ingest.test zeros3.go zeros3_backlog_io_lab_test.go zeros3_backlog_ingest_digest_lab_test.go` then `./ingest.test -test.run '^TestBacklogIngestDigestBatch$' -test.v`. Use a fresh test process for each arm and round. See `raw/` for complete receipts, including exact replay.

Focused native ordinary and outer-retire lanes each passed all seven selected `TestP1A` ingest/lifecycle cases, including concurrent PUT, verified readback/reopen, cancellation and sink errors. Both complete receipts retained. No full gate.
