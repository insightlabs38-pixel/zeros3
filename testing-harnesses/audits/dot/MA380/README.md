# MA380: Price real paged snapshot revisions and policy switching

Follow-up to LR202 with actual fsynced native snapshot page files, 8,192 starting rows, two shapes and five retained revisions. Byte-compare every reconstructed portable frame, verify all tree rows independently and count actual page-file allocations from st_blocks rather than an assumed block floor. Arms: stock 4 KiB target, all-level 2 KiB, leaf-only 2 KiB, leaf-only 3 KiB, and an existing 4 KiB base that switches to all-level 2 KiB at the first revision. Keyed boundary rules, the 64 KiB hard limit, page bytes/format, and portable semantics remain ordinary.

| Target | Compact retained MB | Wider retained MB | Last scan page opens compact / wider |
|---|---:|---:|---:|
| 4 KiB stock | 1.405 | 2.044 | 110 / 172 |
| 2 KiB all levels | 1.196 | 1.888 | 191 / 262 |
| 2 KiB leaves | 1.217 | 1.905 | 190 / 259 |
| 3 KiB leaves | 1.151 | 1.847 | 139 / 211 |
| 4→2 KiB switch | 1.933 | 2.916 | 191 / 262 |

The 3 KiB leaf-only arm saves 18.1% / 9.6% of allocated page-file data, but restores open 26.4% / 22.7% more files. At the first 4→2 switch, 772 / 1,088 KiB were allocated instead of stock's 88 / 108 KiB, and retention had not repaid the rewrite by revision five. It would be wrong to adopt smaller defaults in-place based on a fresh-store comparison alone. Single-sequence write/read times are descriptive and noisy, not a performance verdict. Allocations exclude directory entries, inodes and descriptor files; no cold filesystem or remote latency claim.

Preserve the compatible writer ablation, not a new default. Next: use small logical pages without imposing one OS file per page, or require a versioned fresh-store layout gate, cold page scans, and a longer migration/retention test. Patch applies directly to MA372 and includes LR202's cut arms; compile zeros3.go and both native test files.
