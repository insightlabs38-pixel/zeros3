# MA1840: Dictionary coverage gains reproduced in physical preset consolidation

Actual hot preset packs on pinned DF79. Each arm starts from an identical
closed copy of a native 400-object store, two source implementations:
stock generated small records and varying windows of official Go source.
Three rotations each. The engine consolidates two real packs and retains
their chosen preset context. Compare incumbent, position bitmap with
completed-cover early exit, and an additional exact-pattern grouping
table (MA1837). No source record verification is skipped.

| Fixture | Stock total allocated | Bitmap/early exit | Exact groups |
|---|---:|---:|---:|
| Stock small records | 32.36 MB | 10.27 MB | 13.30 MB |
| Go-source-derived | 302.21 MB | 13.40 MB | 10.73 MB |

All runs transported 600 preset records. Full retained encoded-payload
digests and output bytes matched within each fixture (206,680 / 212,402 B),
and 54 signed whole reads after reopen were exact. Time medians on this
panel favored bitmap in stock data (30.64→22.76 ms) and groups on the
Go-source fixture (121.1→28.8 ms), but the difference between variants
changes with content. Follow up with bounded grouping without a second
large lookup map, and with real cold LZRC dictionary retention.

Reproduce with the adjacent test and launcher, MA1837 prototype generators,
pinned DF79 and LR596 corpus. No production patch in this checkpoint.
