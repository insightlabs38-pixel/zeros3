# MA658: real physical receipts fix the measured quota overshoot

Private serialized reference over the qualified MA655 engine with default prefetch. Same-binary A/A and reference, two repeats at each cap and request pattern, 6,912 exact signed 4 KiB client ranges. Every settled receipt-mode charge equals the independent ext4 st_blocks census; scatter ends below nominal cap.

| Scatter budget | Control physical | Receipt-mode physical | Remote GETs / bytes (unchanged) |
|---:|---:|---:|---:|
| 512 KiB | 561,152 | 487,424 | 228 / 6,600,562 |
| 2 MiB | 2,097,152 | 1,986,560 | 228 / 6,600,562 |
| 4 MiB | 4,284,416 | 2,981,888 | 228 / 6,600,562 |

Repeated cluster cases also matched payload and traffic. The reference serializes writes and adds a descriptor stat; A/A wall timing is noisy and the effective physical capacities differ (especially after early eviction at 4 MiB). Neither robust time gain nor production readiness is claimed, and no hard instantaneous media guarantee is inferred. Preserve the code as an accounting oracle, not a patch selection. [MA659](../MA659/PLAN.md) tests repeat-hit concurrency and closer physical capacities before designing a real receipt path.
