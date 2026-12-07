# MA522 measured: large allocation savings, candidate not yet selected

1,536 native production checks and deep materialized-recipe comparisons; forced two dictionary-encoded PyArrow layouts to retain 24 earlier dictionary dependencies each outside the requested range. Corresponding shape and content checks cover the range-local implementation, not just the diagnostic projection. 41,472 additional exact matched physical reads across eight real layouts and six process runs. The producer guard and 17 recipe witnesses remain identical.

At 4 KiB, allocated bytes/read:

| Native real case | Base → projected |
|---|---:|
| DuckDB HAR561 plain | 690,915 → 347,382 |
| PyArrow Gisette 256 plain | 558,920 → 240,835 |
| PyArrow Gisette 1024 plain | 1,978,660 → 717,607 |
| PyArrow Gisette 1024 Snappy | 2,385,647 → 1,146,383 |
| PyArrow Gisette dict256 | 1,261,451 → 738,186 |
| PyArrow Gisette dict1024 | 4,071,728 → 1,902,799 |

The wide cases reduce 41–64% of allocated bytes in the short lane. Narrow and 64 KiB allocation controls match within observed alias variation. CPU is more complicated: the nominally unchanged 64 KiB Gisette 1024 plain comparator shows +14%/+38% against alias −8%/0%, and dict256 +26%/+8% versus a slightly faster alias. These are not presumed noise or accepted. [MA526](../MA526/PLAN.md) expands only the concerning controls before deciding whether to forward; the candidate remains outside the selected chain.
