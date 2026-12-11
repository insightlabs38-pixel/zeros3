# LR540: pareto repack under both source and replacement budgets

DF77/78, stock 64 KiB manifest cutoff. Apply to matched scratch
copies of two retained histories, at six source budgets each.
The small exhaustive oracle maximizes pack-file reclaim without
increasing the incumbent's estimated staging. Then verify actual
replacement bytes and allocated file blocks separately.

Two of 12 pairs increased physical reclaim while writing less:

| Lane and source budget | Allocated bytes reclaimed | Actual replacement writes |
|---|---:|---:|
| 0, 33% | 602,112 -> 655,360 | 155,792 -> 146,120 |
| 0, 72% | 1,527,808 -> 1,540,096 | 339,260 -> 335,360 |

Lane 0 at 47% reclaimed 4 KiB less while cutting writes 6,348 B;
one other case saved writes with identical physical reclaim.
Lane 1 was unchanged. None wrote more. All 192 signed survivor
reads passed after reopen. The strongest case gained 8.8%
physical reclaim and cut replacement writes 6.2%.

A real improvement in select cases, but not a default policy
recommendation: the result is sensitive to the pack mix and
physical block rounding, and exhaustive search does not scale.
[LR538](../LR538/RESULT.md) covered source-only swap pricing;
this experiment adds the write-side guard and measures apply.
