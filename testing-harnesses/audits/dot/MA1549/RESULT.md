# MA1549: small acquisition scratch, not a cache-policy change

In the native remote read path, borrow fixed scratch for up to four
page pointers and owned indexes. Acquisition still has one lock and
the identical allocation, ownership and wait behavior for the pages
themselves. Larger vectors use the existing heap fallback. These
results are the paired prototype, before a clean qualified patch.

3,072 concurrent exact warm responses across A/B widths and equal
cache hit, miss and zero-GET counters. Warm native read benchmark:

| Read | Heap bytes / allocations stock → scratch | Paired wall ratios |
|---|---:|---:|
| 4 KiB | 9 / 1 → 0 / 0 | .93 / .94 / .73 |
| 48 KiB | 31 / 1 → 0 / 0 | 1.52 / .86 / .92 |
| 128 KiB | 79 / 1 → 79 / 1 | .97 / 1.07 / 1.03 |

The benefit is one warm vector allocation, not lower remote bytes.
Native ownership/disk/reopen controls are being qualified separately.
