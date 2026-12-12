# LR692: Price marginal small-group write amplification

Add closer-to-floor 10/12/20 KiB native cohorts with three or four live content IDs. Compare stock, unconditional 8 KiB eligibility, a two-block threshold, and that threshold plus estimated freed bytes at least twice the live bytes copied. The new modes affect only the experiment and retain stock handling above its original floor.

| Cohort | Stock mean allocated | 8 KiB trigger mean | Ratio gate mean | Ratio gate vs 8 KiB compaction bytes |
| --- | ---: | ---: | ---: | ---: |
| 10 KiB, 3 keys | 29.3 KiB | 8.0 KiB | 14.0 KiB | 14,342 vs 41,747 |
| 12 KiB, 4 keys | 37.3 KiB | 12.0 KiB | 18.7 KiB | 19,086 vs 55,588 |
| 20 KiB, 4 keys | 36.7 KiB | 12.0 KiB | 18.0 KiB | 28,515 vs 56,118 |
| 56 KiB, 3 keys | 44.0 KiB | 8.0 KiB | 8.0 KiB | 46,332 vs 46,332 |

These are means across six measured post-compaction states and bytes submitted to the group write function, not SSD traffic or directory/header writes. All 96 cycles reopen exact object bytes. The plain two-block gate avoids one marginal rewrite at 10/12 KiB; the ratio gate cuts early-write traffic by roughly two thirds in those cases, still leaving roughly half the stock occupied bytes. At a higher garbage fraction it deliberately does not avoid writes. Keep as an explicit idle/offline policy candidate; the unchanged default remains appropriate without concurrent low-churn evidence.
