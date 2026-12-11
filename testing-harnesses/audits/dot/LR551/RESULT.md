# LR551 | Explicit lifetime separation flips with retention

DF77/78, actual pinned ZIP histories from LR548 and disjoint immutable DF58 archive bytes. Use 128 KiB objects so both layouts use the existing segment writer. Compare period-mixed sealing against known rolling-release versus fixed-catalog classes; this is a layout experiment, not a replacement storage format or prediction oracle. Verify every final pack and all 248 signed survivor objects.

| History retention | Layout | Actual allocated pack bytes reclaimed | Actual replacement pack writes |
|---|---|---:|---:|
| No prior | Period mixed | 3,313,664 | 4,349,638 |
| No prior | Class separated | 3,305,472 | 1,790,477 |
| One prior | Period mixed | 1,650,688 | 2,245,766 |
| One prior | Class separated | 1,658,880 | 3,437,428 |

Initial allocation was 11,427,840 bytes in both layouts. Known-class separation wrote 59% less when both old releases expired, but 53% more with one historical version retained. Actual reclaim stays within 8 KiB. Class separation alone does not preserve good release-epoch boundaries; LR552 tests that without using future liveness. No default change.

Readings: [eFDP preprint, Nov. 2026](https://arxiv.org/html/2611.06461v1) measures how grouping can go stale and prices limited placement options; the [FDP benchmark](https://arxiv.org/html/2610.02676v1) separates known WAL/SST classes; [WARP, FAST '26](https://www.usenix.org/system/files/fast26-song.pdf) observes controller-specific behavior. This engine measures host pack replacement writes and ext4 allocation, not SSD-level WAF.
