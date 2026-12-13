# LR807: measure raw-repack staging instead of pricing from old stored bytes

Eight actual offline repacks combine two release-derived member cohorts,
raw/DEFLATE source packs and absent/present verified outside copies.
The apply writes raw packs in the original tiers. At each stage fsync
measure file lengths and allocated ext4 blocks; after apply reopen and
compare all 576 surviving payloads.

| Unique-source fixture | Current estimated output | Actual synced raw staging | Actual allocated ext4 bytes |
|---|---:|---:|---:|
| curl, raw source | 1,366,309 B / 14 packs | 1,366,149 B / 12 packs | 1,396,736 B |
| curl, compressed source | 279,886 B / 3 packs | 1,366,149 B / 12 packs | 1,396,736 B |
| libarchive, raw source | 724,907 B / 8 packs | 724,987 B / 9 packs | 745,472 B |
| libarchive, compressed source | 229,017 B / 3 packs | 724,987 B / 9 packs | 745,472 B |

The checked, per-tier model predicted exact pack count, copy count and
synced logical staging bytes on all eight. The index-only model was
conservative on the four outside-copy controls and exact otherwise.
The loose copies reduced required records from 72 to 60 in every such
control. The 12,093,228 hosted finite cases support the count bound
when verified copies remove a subsequence before raw packing.

Compressed-to-raw makes the stock forecast 4.88× low for curl and 3.17×
low for libarchive before allocation rounding. The scoped predictor
is reusable test code, not a new option or capacity guarantee for
compression, reconstruction order, format migration or other writers.
See DECISION.md and SOURCES.md for scope and source-to-test links.
