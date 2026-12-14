# MA3235: Narrow first-page selection, no resident cache

For large flat, unfiltered first pages only, partition in place after
the unchanged snapshot unlock, keep exactly K+1 lowest compound
tuples, and sort those. Work budget falls back to typed sort; guard
keeps small, grouped, late and narrow-prefix cases on stock. There is
no additional durable state or cached pointer retention.

Normal and race tested sorted, reverse, all-equal and many
same-key selectors with distinct IDs. Twenty-four signed trial
pages per lane matched the six stock pages with exact raw XML,
including grouped/prefix/late fallback.

Three-run method medians with duplicate-stock ordering control:
| Roster / page | Stock / partition / duplicate stock |
| --- | ---: |
| 16,384 / 32 | 4.66 / 1.07 / 3.78 ms |
| 16,384 / 1,000 | 3.70 / 1.35 / 4.67 ms |
| 65,536 / 32 | 24.85 / 7.61 / 20.96 ms |
| 65,536 / 1,000 | 23.46 / 7.47 / 21.26 ms |

Same ~0.57–2.79 MB allocation because roster capture is intentionally
unchanged. The 4,096-row control did not enter partition selection.
This is promising CPU evidence, not reduced writer lock hold or
signed tail latency. MA3241 tests those behaviors before promotion.
