# MA2140: First authority read after a full reopen

Each arm opens a release-derived curl store and makes an exact object read, through the native authority map, 12 times per pair, seven rotating pairs. Compare stock with exact-sized active-group reads, reusing the active entry slice backing, or both. All 336 full reopen/read cycles validate the same object, winner offsets, sealed state and active entries.

| Arm | Paired allocated bytes | Paired CPU | Paired wall |
| --- | ---: | ---: | ---: |
| Exact-sized read | 0.685× (7/7) | 0.843× (5/7) | 0.818× (5/7) |
| Entry backing reuse only | 0.991× (7/7) | 1.019× (2/7) | 1.011× (2/7) |
| Both | 0.678× (7/7) | 0.844× (6/7) | 0.828× (7/7) |

Values are medians of per-pair ratios. Counts in parentheses are wins over stock. The isolated backing reuse does not justify patch complexity. This is warm, process-local open-to-first-read, not cold disk performance.
