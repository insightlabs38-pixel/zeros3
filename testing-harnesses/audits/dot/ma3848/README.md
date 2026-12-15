# MA3848: clean no-delta Git root streaming
The clean patch streams only full roots after the existing metadata
pass proves the pack has no delta entries. Both original verification
passes, type/size checks, duplicate handling, lazy ID resolution and
the existing REF/OFS restore loop are retained.

Real independently generated Go and zlib packs passed full, REF_DELTA
and OFS_DELTA controls. Across each lane, all 13 Go and 29 zlib objects
in each geometry matched Git IDs, object bytes and accounting, and the
eight legacy SHA fixtures were locked by existing wire/range coverage.
The clean full-root lanes allocated 276,592 B (Go) and 29,600 B (zlib);
independent paired MA3818/MA3820 cost receipts provide the materializing
stock comparison (16.45 MB and 1.25 MB respectively). These are not
delta-heavy savings; those branches use the original path.

Root producer identity, normal/race, linux/amd64, linux/arm64 and exact
forward/inverse passed on DF108/109 a3312015460ea99e451a681aafd875b38edab760.
