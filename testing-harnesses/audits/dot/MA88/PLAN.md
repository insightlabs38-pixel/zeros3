# MA88: Parquet exact page analysis and codec replay

- Baseline: closed DF40 with the qualified LR52 patch stack. Contiguous source 125531–126285. MA89 starts 126286 (native decoder).
- Audit redundant exact compression analysis, repeated layout proof, allocation decisions and first-use costs across NONE, Snappy v1/v2, Zstd, LZ4 and Brotli. Use known producer fixtures plus pulled or generated real data; preserve unsupported controls.
- Test per-page Zstd allocation hints derived from actual checked lengths and compare dense fallback, original bytes, exact matching recipes and bounded distribution. Separate writer comparison buffering from state limits.
- Pass 2 may reuse bounded results only after the current page payload and header identity match a fully checked pass 1 result and only where codec state cannot alter the selected artifact. Track source mutation/short read and no-emission rules; keep hypothetical cache as optional if heap retention or admission cost dominates.
- Test deterministic preferred path fast comparisons, the LZ4-only cold start dependency on Brotli, and exact logical output, original recipe digest, components, signed requests, and unsupported-path handling.
