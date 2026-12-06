# MA98 PROMISING: bounded Compact Thrift collection skips

Closed DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427, 130914–131293 and immediate Parquet footer, page-header and index consumers. A real large-index scanner win, not a whole-file or S3 speedup. No stored bytes, metadata shape, dependencies, or default policy change.

The selected path skips fixed-width booleans, i8s and doubles in large lists/maps only when the complete batch is present and the old depth/value budget can cover it. Collection boolean truth bytes keep the original uncounted skip treatment. For integer lists, only full words of separately terminating one-byte varints in the initial region are advanced. Any continuation, short buffer, or tight budget returns to the original item loop. Failure class, first consumed position, nesting depth and accounted values remain exact; no new acceptance policy. One/two-byte, whole-varint, callback and unconditionally repeated word variants were explored separately.

| Local paired pinned-CPU median | Base → selected |
|---|---:|
| 32 genuine large Go Parquet index spans, 212,097 B | 1,052 → 747 µs |
| 64 short native index spans, 4,960 B | 27.2 → 28.5 µs |
| Independent 32,768 short i32 values | 475 → 3.58 µs |
| Same count, mixed-width i32 values | 501 → 498 µs |
| Independent 4,096-entry fixed double/i8 map | 116 µs → 34 ns |

The very large fixed map win is arithmetic skip: the parser already ignores individual contents and need not touch their bytes. Do not apply that number to consumed values or whole files. Trace confirmed ordinary page headers have 13,276 scalar varints (~94% one/two bytes) and no lists; normal typed native footer/page timings were mostly near baseline, with small footer lanes as high as 1.32×. Individual parsed index spans were physically emitted by a compatible producer; this direct skip assay does not mean current engine ingest scans every index that way. Broader scalar acceleration was mixed and not retained.

Independent parquet-go Thrift writer: 129 controls with 5,418 bounded differential cases; 90,992 scalar states; 17 real Parquet files, 8,106 header parses and 96 physical indexes totaling 217,057 bytes. Native full reconstruction, 85 direct 4 KiB/prefix/tail ranges and eight signed responses after close/reopen/deep verification matched. Race, vet, standalone build and 126,785 differential fuzz executions passed. Complete root suite and hardware other than Linux x86-64 not run.

Keep as a narrow research candidate for real large index inspection; do not promote it as a general read improvement. Continue MA99 at the structured codec adapters. Preserve explicit hash authority and lookup semantics if investigating repeated CPU work there.
