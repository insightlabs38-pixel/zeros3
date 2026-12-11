# LR552 | Separate release epochs as well as known lifetime class

Replay LR551's real pinned 128 KiB object panel (rolling ZIP revisions plus stable catalog bytes), adding per-revision sealing for the rolling objects and one separate stable-catalog class. All three arms use the stock DF77/78 segment, pack, prune and repack formats. Epochs are known when written; this does not use future liveness. Verify every remaining pack and all 558 signed survivor parts.

| Prior releases retained | Period mixed writes | Class-only writes | Epoch + class writes | Reclaimed ext4 pack bytes (mixed / epoch) |
|---|---:|---:|---:|---:|
| 0 | 4,349,638 B | 1,790,477 B | 142,342 B | 3,313,664 / 3,305,472 |
| 1 | 2,245,766 B | 3,437,428 B | 142,342 B | 1,650,688 / 1,650,688 |
| 2 | 0 | 0 | 0 | 0 / 0 |

Reclaimed space stays essentially the same while epoch separation reduces replacement writes by about 97% and 94% in the first two retention modes. It starts with one extra pack relative to period-mixed (4 instead of 3), keeps an extra pack afterward, and finishes 12 KiB/4 KiB larger, respectively. The no-expiry case proves there is no write benefit without obsolete data.

These packed corpus results support a candidate for explicitly versioned release streams, not a default. Cross-epoch dedup may tie old packs to stable content and directory fragmentation can increase read cost. LR553 tests overlap and measures native read geometry; no SSD-level WAF, predicted lifetime, or format claim.
