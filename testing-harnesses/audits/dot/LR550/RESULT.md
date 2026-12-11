# LR550 | Admission under a shared identity budget and a phase shift

Reuse the native verified LIST identities in LR549; no new HTTP run or persistent cache. Charge resident timestamps, ghost identities and coarse prefix-region identities against the same identity limit. This is not an equal measured heap budget. Compare admit-all LRU, bounded per-record second touch, and a small recent-prefix second-touch gate. For the phase shift, combine whole native page traces into four held-out hot-prefix changes without reordering rows inside a page.

| Trace / identity budget | LRU hits / inserts | Ghost hits / inserts | Region hits / inserts |
|---|---:|---:|---:|
| Stable interleave, 512 | 0 / 8,192 | 0 / 0 | 2,304 / 256 |
| Phase shifts, 512 | 512 / 11,776 | 0 / 0 | 512 / 7,168 |
| Phase shifts, 1,024 | 3,584 / 8,704 | 1,792 / 512 | 2,560 / 5,120 |
| Repeated prefix, 256 | 7,936 / 256 | 0 / 0 | 0 / 7,936 |

Each scheme can lose badly when its metadata takes working-set space or hot prefixes change. Stable-prefix gain alone is insufficient. [HARE, FAST '26](https://www.usenix.org/system/files/fast26-ye.pdf) highlights that cache allocation has to be priced alongside other resources; this application must also price maintenance and failure-observation semantics. Keep current verification admission. No production cache selected.
