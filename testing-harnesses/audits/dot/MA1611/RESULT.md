# MA1611: materialize only multipart prefixes actually returned

DF73/74. A matching prefix is already a substring of the stored
key. Compare that borrowed substring while scanning delimiter
groups, then clone only emitted common prefixes. Keep group and
tuple marker logic unchanged. Compare against both stock and
MA1609's prefilter/typed sort. 160 exact signed pages.

| Grouped case, ten calls | Stock allocations | MA1609 | MA1609 + prefix change |
|---|---:|---:|---:|
| Late grouped marker | 8,150 | 8,060 | 200 |
| Within a prefix, late marker | 31,900 | 31,830 | 400 |
| Ordinary groups-first | 290 | 270 | 270 |

Late grouped allocated bytes 610,000 -> 484,240 beyond MA1609,
and within-prefix 1,571,920 -> 1,069,040. CPU effect beyond
MA1609 varied; qualify the change for allocation, not a broad
response-time claim. Flat listings are untouched by grouping.
