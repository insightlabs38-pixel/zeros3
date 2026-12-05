# MA39: exact archive stream work and initial Zstd block machinery

Primary scope: DF38 closed `7a97e801e273c9a56317590a25b14cfd5549bb70`, `repIRStreamConfig` through `repZShistory.exec` (70357–72405), immediately after the actual MA34 coverage. Preserve exact gzip/Zstd source bytes on replay, plaintext identity, unit boundary/seek index, build flags, validation, CRC, and every durability/hash contract. No live store or branch writes outside audit evidence.

Separate the mechanisms before composing:
1. Skip collecting prediction-only DEFLATE tokens when the header is fixed, stored or explicitly not guessed; observe legacy/dynamic default and explicit header mode.
2. Remove synchronous-channel allocation while preserving queue length/order, sink error timing, and parallel signaling. Measure one and three workers, including cancellation/ordinary sink error and exact unit policies.
3. Price zlib prediction's three tree/array allocations separately from replacing generic slice equality with exact typed equality. Preserve nil/empty semantics and every zlib tie decision.
4. Copy overlapping Zstd matches by geometric growth after a literal seed, with no change to frame/history bounds, repeat-offset checks or append semantics; compare distance 1–64 against wider, small/large literal lengths and native Zstd workloads. If profiles reveal FSE forward lookup or per-block scratch as a stronger lead, isolate as an additional control, not a mixed patch.

Baseline and scored fixtures should include pinned authentic gzip release archives used by prior batches and Zstd of the same held-out corpora plus normal encoder controls. Match encoded bytes, fallback path, stats where meaningful and seek indexes. Report warmed Go CPU/wall, allocations, and native storage/signed correctness separately. Do not infer service gains from parser-only tests.
