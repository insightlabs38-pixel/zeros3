# LR885: Independently decodable key blocks for the detached upload roster

[VLDB Journal, 2026](https://cs.purdue.edu/homes/csjgwang/pubs/VLDBJ26_BtreeCompression.pdf) compares common head-prefix and predecessor-delta approaches. Test both on the current MA3230 baseline, which already uses 16-byte metadata rows plus detached ISO text, not the earlier 40-byte row. [OptFSST, ADMS 2026](https://vldb.org/2026/Workshops/VLDB-Workshops-2026/ADMS/ADMS26_4.pdf) explores a different solution: symbol tables allow independent string decompression, but training and query-key handling need separate measurements. A [SuRF truncated trie](https://pdl.cmu.edu/PDL-FTP/Storage/surf_sigmod18.pdf) is useful for filtering, not a substitute for the exact original key and upload ID.

Each independent block stores its common prefix once, a suffix
offset per row, and no duplicate key anchors. Its comparison
needs one row, not its predecessors; this Python model joins its
two slices for each comparison. Adjacent coding stores its
restart anchors, then decodes forward. Both price ISO payloads,
opaque IDs, timestamp offsets, and all block/row offsets.

| 16-row blocks | Rows | Current | Adjacent | Independent |
| --- | ---: | ---: | ---: | ---: |
| curl, 11 tenants | 52,965 | 5.65 MB | 4.00 MB | 3.91 MB |
| curl, 16 tenants | 77,040 | 8.22 MB | 5.82 MB | 5.69 MB |
| libarchive, 16 tenants | 28,352 | 3.53 MB | 2.34 MB | 2.41 MB |
| CMake release holdout | 30,659 | 3.76 MB | 2.62 MB | 2.81 MB |
| CMake hashed control | 30,659 | 4.17 MB | 3.96 MB | 3.89 MB |

No independent-block variant newly crosses 4 MiB relative to the
adjacent variant on these shapes at width 16. The CMake holdout
favors delta for space by 7.3%; its randomized counterpart does not.
Do not replace the detached arena based on these bytes alone. The
case for a native independent-block trial is reduced serial decoding
for compound markers, not uniquely better capacity.

All 48,000 ordered page comparisons and full round trips matched.
Release paths are real; sessions, IDs, tenant expansions and the
hash control are generated. P95 work for independent blocks is
binary-search comparisons; for deltas it is extra decoded rows.
These are different units, not timing. No allocator, build, overlay,
or HTTP performance is inferred. Reproduce with
`python3 lr885/compare.py .` in the native audit root.
