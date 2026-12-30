# Actual ORC integer widths, no-index and all-null controls
Real Go source file sizes and line counts transformed into signed short/int/bigint, controlled int64 extrema and entirely null bigint; four actual PyORC outputs NONE/ZSTD × no-index/index1000. Independent full Arrow and PyORC values, exact native selection receipts for every group and column (MSB validity plus little-endian int64). Source physical identities fixed; no native claim until 4076 qualification.

Initial int input exceeded declared int32 range on large source files (row827 expected7,562,323,892); PyORC and Arrow returned different interpretations. This was an invalid fixture, not a verified interoperability regression. Preserve diagnostic; corrected deterministic mapping places all values inside the declared signed int32 range. Keep exact bigint extrema and null checks.

PASS corrected four actual producer files and all24 exact group receipts, six all-null groups. Both independent readers agree across the declared signed short/int/long domain, including min/max bigint and no-index. Native4076 draft will verify these separately from the 288 Java/PyORC RLE-index selections.
