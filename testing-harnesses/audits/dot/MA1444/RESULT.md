# MA1444: co-locate COVER frequency and window state

Packed one 16-bit distinct-record count and one 16-bit training/window field into a uint32 per existing hash bucket. The scored hash, fixed windows, scan order, segment epoch/ties and resulting dictionary do not change. Four pinned release panels and maximum-count, record-boundary and empty controls produced identical dictionary bytes. The work table is the same size as the two old arrays; each cell is now adjacent rather than on two cache lines.

| Fixture | Stock median | Packed median | Packed faster |
|---|---:|---:|---:|
| curl, 256 rows / 16 KiB target | 6.92 ms | 6.46 ms | 2/7 |
| nginx+jq, 256 / 16 KiB | 7.96 ms | 8.24 ms | 4/7 |
| curl, 1,024 / 96 KiB | 49.2 ms | 39.7 ms | 7/7 |
| nginx+jq, 1,024 / 96 KiB | 50.5 ms | 42.1 ms | 5/7 |

Large COVER calls were 17–19% faster in these brackets. This is not an end-to-end pack or LZRC throughput claim. Small-table timing was mixed. The experiment remains test-only until measured through actual dictionary selection and verified complete pack output.
