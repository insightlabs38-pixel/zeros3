# MA1289: an ordered history planner uses less memory; persisted scan remains

Pinned DF69/70 engine, no product modifications. Three arms: stock
map/copy-sort; the same map with guarded ascending-history selection;
and that selection over the ordered namespace iterator. Both histogram
shapes used real object overwrites. After writing a durable checkpoint,
reopen asserted the iterator actually consumed persisted history rows.
240 interleaved timed cells, with exact plans and serialized frame
bytes after each cell. Unsorted/tied sequences retain the old fallback.

| Cohort, 512 keys / 1,536 historical rows | Stock / selector / streaming allocated bytes per call | Median ms per call |
|---|---:|---:|
| Live, bucket-wide selects 1,024 | 667,482 / 626,522 / 515,054 | 0.658 / 0.531 / 0.404 |
| Live, keep-none-selected | 169,194 / 128,232 / 16,762 | 0.370 / 0.316 / 0.037 |
| Reopen, bucket-wide selects 1,024 | 1,195,934 / 1,154,974 / 1,043,506 | 0.990 / 1.806 / 1.291 |
| Reopen, keep-none-selected | 697,642 / 656,684 / 545,214 | 0.739 / 0.667 / 0.554 |

The 56-key/1,120-row deeper cohort reproduced bulk allocation
savings but showed smaller differences on selected-history scans.
Point and prefix/age controls were exact. No universal speed claim:
the all-selection persisted lane did not get faster here, and
hundreds of KiB are still allocated to decode rows even in the
no-op persisted lane. Next isolate validated projection of selected
fields without skipping stored-row integrity checks.
