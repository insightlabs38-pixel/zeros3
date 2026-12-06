# MA99 EFFECTIVE: exact SST range metadata and checked writes

Closed DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427, 131364–131604 with SST parser/range and builder CAS call sites. The adjacent Parquet parse-once work was already covered by MA93 and is not claimed here. Original data, recipe/member digests and fetch order are unchanged. Patch-only publication.

- Validate the authenticated SST head and stored-member roles once per call. Range/full decode reuse that parsed recipe; Expand still validates without reading CAS. Borrow the immutable member digest table within the invocation, eliminating the temporary whole recipe and duplicate digest table. Verify logical total bytes, exact member count and declared table size.
- Walk preceding physical block offsets and record ordinals together and stop at the first overlapping block. No temporary O(block-count) offset array. The same validated groups are read and the same blocks are rebuilt.
- After the existing explicit SHA-256 equality check, reuse the verified digest for the synchronous builder call. Larger outputs still validate chunking, virtual descriptors and logical digest. An independent hash-only patch isolates this arm. Do not collapse the generic Size probes: a seeded second metadata error was observable and continues to be propagated.

| Same fixture, 4 KiB CPU path | Base → selected | Bytes allocated |
|---|---:|---:|
| 455-block Go Snappy, head | 327 → 131 µs | 458 → 216 KB |
| 15,817-block Go Snappy, head | 3.95 → 2.10 ms | 6.51 → 2.80 MB |
| 15,817-block Go Snappy, middle | 3.73 → 1.78 ms | 6.52 → 2.81 MB |
| 15,817-block Go Snappy, tail | 4.25 → 1.81 ms | 6.79 → 3.09 MB |
| 8,187-block Go NONE, middle | 2.46 → 1.45 ms | 4.29 → 1.87 MB |

Three independent interleaved processes per arm. Larger whole reads are dominated by reconstruction (0.95× and 0.98× on the two dense files). The hash-only ingest comparators showed ~6–8% lower local median for the SSTs and nearly flat Parquet, with unchanged allocations. Full ingest timings differed between builds and are not attributed entirely to hashing. Read instrumentation shows identical bounded CAS fetch/stat traces; timings isolate CPU and do not imply cold media/network performance.
An independent CPU/heap profile still attributed 65% of sampled allocation bytes directly to the one remaining parser after the patch; this supports further work on compact checked metadata, not another unconditional parse shortcut.

Eight real SSTs, including independent RocksDB LZ4, LZ4HC and Zstd: 25,522 source-table blocks and 24 recipes across three forms, with 192 exact direct ranges and no expansion fetches. Three physical builder roots flushed and passed deep proof/reachability; eight signed responses after reopen. Build, vet, focus race and split differential fuzz are in raw. No whole repository suite or wire changes. Recent DF42 activity was a live checkpoint, not the closed experiment source.
