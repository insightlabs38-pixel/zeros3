# LR558 | Broader pack consolidation erases the lifetime-placement win

Same six-catalog-update, eighteen-cycle corpus and one-version retention from LR556. In the epoch-and-family layout compare no optional consolidation with a 512 KiB or 2 MiB threshold, both using the stock three-pack eligibility threshold. All 3,348 signed live parts and full pack verifications pass.

| Consolidation threshold | Cumulative replacement bytes | Selected consolidations | Final packs / allocated pack bytes |
|---|---:|---:|---:|
| None | 159,812 | 0 | 7 / 11,894,784 |
| 512 KiB | 159,812 | 0 | 7 / 11,894,784 |
| 2 MiB | 29,558,113 | 12 | 5 / 11,882,496 |

The 2 MiB rule removes two final packs and 12 KiB of allocation at roughly 185× the replacement writes of no consolidation. It even exceeds the 20.88 MB mixed-layout cumulative write cost from LR556. Given LR557's zero extra warm opens at the real descriptor cap, this footprint reduction does not earn the write tax in the tested corpus. Keep optional consolidation unchanged; no general threshold recommendation, no SSD-device amplification claim.
