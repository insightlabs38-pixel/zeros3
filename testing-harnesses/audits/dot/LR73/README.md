# LR73 complete: charged CLR template and reference compression

**PARTIAL. No engine promotion.** Frequent masked signature shapes do not materially shrink authentic V1 packs. The best adjacent lane, local dictionary coding of two-byte tiles in the already emitted signature-reference stream, shaved 0.046% of historical pack bytes across 13 real families (equal-weight geometric mean). It is a tested lab option, not a storage feature.

| Experiment | Measured result |
| --- | --- |
| Explicit-gap full signatures or width-factored shapes | No history win; Roslyn offered about 25,000 substitutions but stock DEFLATE won every adaptive frame. |
| Heap ordinal bitmap using existing exact length prefixes | Better proposal overhead, but local exact/shape stayed at parity or noise. Charged prior dictionary +0.031% on average and up to 4 versus 3 p95 fetches for blob-only windows. |
| Prefix and overlapping-fragment DP | Adaptive DP stayed at stock. Forced DP increased history size +0.513% on average, maximum blob-only p95 bytes 1.171×. |
| Reference tile transpose or local dictionary | Best was two-byte atoms: Dapper −0.3355%, Json.NET −0.1932%, CoreLib −0.0039%. No p95 fetch or byte increase for that lane, including known #Blob windows. Dapper's 0.3355% win occupied the same allocated pages. |

The independent second holdout was official Microsoft.CodeAnalysis.CSharp (three releases) and Dapper (two), with acquisition receipts. On Roslyn the deletion-without-recovery diagnostic removed 140,355 compressed bytes in eligible masked signature payload, about 2.24% of actual pack bytes; CSharp removes 268,868 B of shape and 408,196 B of reference-stream material (659,328 B jointly because coding interactions are non-additive). These are counterfactual prices, neither viable codecs nor formal lower bounds. There is materially more signal in reference bytes for CSharp than the local atom slice recovered. Do not confuse hash-prefix tile widths with actual native identifier boundaries.

352 physical configurations, 913 history restores plus 352 separately materialized newest-only restores and 89,856 exact sample reads across uniform cold, uniform warm and targeted cold #Blob windows. Shared dictionaries, when used, were charged in history and latest-only footprints. A separate no-prior materialization recoded newest objects without that dependency. The read test starts after opening an authenticated V1 pack and reading its catalog; it measures bytes and requests for reconstructed normalized payload spans, not HTTP ranges, timing, or arbitrary original-file bytes. Seven primary papers and full-text access receipts are in [literature](LITERATURE.md).

Scoped race covered seven physical pack cells plus the four synthetic inverse suites. Vet passed.

MA121 remains the preferred source. Keep the experimental sources and negative controls under code/ for later study.
