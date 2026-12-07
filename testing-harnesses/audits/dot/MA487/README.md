# MA487: extra control on authentic optional Parquet layouts

The compact layout candidate and its baseline each replayed all 11 producer fixtures in 132 fixed-work process-CPU samples (8 full decodes per sample, zero measured collections). Exact producer and recipe equality for these fixtures is independently established by MA486; this CPU test writes into a sink.

All three explicit-layout DuckDB controls add exactly six heap calls, one per optional page. Despite that, allocated bytes remain within 0.12% of prior, and sampled CPU medians do not increase: uncompressed 649→613 µs, Snappy 2,454→2,283 µs, Zstd 5,589→4,787 µs. The one full-file CPU regression in the 11-case panel was PyArrow Zstd V1 (+2.35% median), not an explicit-layout case. This does not clear the shorter 16/128-column range CPU regressions observed in MA486. Reuse MA470's fixed-work Linux harness in both MA486 source trees; raw logs record both process orders. Do not infer an end-to-end speedup.
