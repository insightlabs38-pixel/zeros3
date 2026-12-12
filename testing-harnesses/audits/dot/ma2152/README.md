# MA2152: Select compaction backing by victim density

Retest both native 1 MiB MA2146 replays; compare stock, reuse scratch on all bounded victims, reuse only when at most half the victim payload is live, or exact-size independent reads only. All arms reuse decoded entry capacity except stock. Dense victims that keep most frames can use their existing exact buffer instead of retaining both a scratch buffer and clones. This changes no winner predicate or frame validation.

| Density-aware, against stock | Allocated bytes | CPU | Wall | Retained frame backing + scratch |
| --- | ---: | ---: | ---: | ---: |
| Sparse | 0.368× (7/7) | 0.500× (7/7) | 0.684× (7/7) | 5,283,840 → 4,190,530 B |
| Dense | 0.779× (7/7) | 0.944× (5/7) | 1.038× (3/7) | 3,170,304 → 3,152,355 B |

Ratios are medians of seven pairs and parentheses count wins. Every run preserves all 112 reopened objects, winner/older/group metadata and the original exact reclaim report. Always-reuse raises dense backing to 3,590,305 B, while adaptive and exact-only use the same dense backing. Demo timing favors always-reuse on dense maintenance by wall median; the reason to prefer adaptive is the memory tradeoff without giving up a reliable latency gain. These are specific backing counts before append, not a claim about the process RSS.
