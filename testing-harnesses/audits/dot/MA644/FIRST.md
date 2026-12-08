# MA644: exact online report trial removes measured large scans

Compared unchanged MA639 and an independent unchanged alias against the private trial on actual online offload via the normal signed loopback store. All 48 exact arms retained exact uploaded/readback receipts, exact current object reads, and the same reported physical bytes. No stock public entry has been changed. Only the final reported disk-usage sample moves; the initial physical reconciliation and all existing write-side accounting and proof stay.

| Online, 4,096 physically tracked files | Native visits → trial | Base/alias → trial ms (CPU0) | Base/alias → trial ms (CPU8) |
|---|---:|---:|---:|
| 8 groups | 36,864 → 8,192 | 140.52/141.23 → 114.24 | 143.11/184.63 → 112.13 |
| 24 groups | 102,400 → 8,192 | 392.59/436.70 → 296.87 | 474.53/409.93 → 283.55 |

Fresh-reopen controls kept zero visited entries; their timings were noisy. The live-object fixture shows material paid work, but is not a WAN benchmark or a claim for the fresh CLI. Follow-up cancellation and actual concurrent pressure replays are separate so their results cannot be inferred from these clean receipts.
