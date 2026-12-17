# MA4862: selective cold decode admission retains the mixed-case benefit
Every response matched exact signed JSON and fresh page check counts.
In the early arm, cache allocation is only admitted after eight repeated
checked pages among the first 128. Otherwise the scan remains a cold
decode without retained pages. Normal and race both passed.

| Roster / lane | Checked | Decodes stock / always / gated | Alloc MB stock / always / gated | Gated nominal held |
|---|---:|---:|---:|---:|
| Mixed ordinary | 463 | 463 / 211 / 219 | 37.529 / 32.344 / 32.527 | 0.629 MB |
| Mixed race | 489 | 489 / 197 / 204 | 37.603 / 31.992 / 32.122 | 0.684 MB |
| Late ordinary | 478 | 478 / 374 / 478 | 37.492 / 35.583 / 37.491 | 0 |
| Late race | 482 | 482 / 366 / 482 | 37.525 / 35.433 / 37.524 | 0 |
| Spread ordinary/race | 480 / 475 | Every page decoded in every arm | 37.56 in all arms | 0 |

For the mixed roster the gated arm beat both rotating stock controls in
CPU and wall in all six comparisons (normal and race combined).
Late and spread timings remained noisy. Gating explicitly forgoes a
roughly 2 MB allocation saving on late sharing in this fixture; it is
an admission tradeoff, not a claim that late sharing never helps. No
fresh authentication skipped. Held bytes are an estimated per-scan
budget, not measured RSS. Carry only as a separately qualified
catalog-only path with no warm memo or other walk changes.
