# MA1093: qualified independent V2 Parquet page assembly

[Clean patch](v2-page-assembly.patch) joins the exact header, levels and verified compressed payload into one buffer, after checking the full payload length against the existing V2 header. V1 and codec predictors are unchanged. Zero-fuzz application to pristine DF65/66 matches the tested source SHA.

Exact direct replay matched across 114 producer-written V2 pages, including an empty compressed Zstd body. Signed whole and range reads survived reclaim/packing and reopen on wide Apache Arrow V2 Snappy, upstream narrow V2 Snappy, and wide V1 control; deep verification and both scoped race tests passed. [MA1089](../MA1089/RESULT.md) measured 2.7–5.4% less total V2 replay allocation, without a stable CPU gain or any change to V1. No storage or timing claims beyond those controls; not integrated.
