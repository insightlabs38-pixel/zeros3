# MA1653: whole-open scan workspace holdout

DF77/78 with [MA1646](../MA1646/RESULT.md) in every arm. Compare
incumbent scan allocations, the [exact map filter](../MA1652/RESULT.md),
[bounded record blocks](../MA1650/RESULT.md), and both.

| 6,144-unit dense checkpoint | Incumbent B/open | Map only | Blocks only | Both |
|---|---:|---:|---:|---:|
| Shared open | 11,860,160 | 11,244,976 | 9,867,704 | 9,250,256 |
| Owner open | 11,876,432 | 11,772,360 | 10,141,920 | 9,260,456 |

Ten rotated rounds per mode and shape, 160 exact signed reopened
GETs. Dense allocation fell roughly 22% for the combination.
Dense wall-time medians improved modestly; the wide-tail control
had mixed CPU and allocator readings. The block path deliberately
does not run below 1,025 entries. No broad startup-latency claim.

The lightweight native screen compiled in 18.8 s and used about
1.1 GiB peak compiler RSS on this run. It uses byte-for-byte
extracted stock independent request-signing helpers. It is a
faster screen, not a substitute for full-package race/qualification
of a clean production patch.
