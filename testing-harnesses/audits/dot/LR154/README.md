# LR154 complete: soft birth boundaries avoid small-file proliferation

**Two policies met the frozen model gate.** Order by first root and first visit, but let successive birth groups share the last slab. Compare against global digest, hard birth groups, hard sharedness groups, and coordinate-only walking. The fit guard uses soft boundaries only when global digest packing fits in eight files; otherwise it keeps hard birth groups. This is retained offline history, not an online classifier or a latency estimate.

2,358 cells, 12 native histories, three caps (64/256/1024 KiB); original histories are reference only. Each of 393 shape/cap/expiry combinations preserved visits and raw bytes across every arm. The three new generated corpora were verified through actual native leaf decode and row identity.

| New holdout (256 KiB) | Global → soft FIFO opens | Global → soft post-expiry modeled bytes |
|---|---:|---:|
| Sliding prefix | 1,124 → 36 | 2,236,416 → 1,552,384 |
| Alternating families | 1,316 → 66 | 2,191,360 → 1,486,848 |
| Narrow tail | 1 → 1 | 196,608 → 167,936 |

Soft birth reduced modeled last-root allocation a median 30.59%, without >1% initial allocation growth or a read-open regression. Fit guard passed too (30.95%). Hard birth created twelve files out of one on narrow-tail; coordinate walking reduced wide file opens but hurt post-expiry allocation on two new histories. Model correctly omits filesystem extent metadata, as measured in MA241; MA243 checks physical allocation and opens. Prefer soft birth as the simpler candidate, with no default behind this model alone.
