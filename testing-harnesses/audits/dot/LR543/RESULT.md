# LR543 | Bounded second-touch admission under mixed namespace reads

Same published DF77/78 namespace replay as LR542: 24,576 objects, 138 persisted pages, 1 MiB shard-bounded cache. Eight distinct demand pages are now proven fully resident before each scan. Compare stock LRU, first 1 and first 4 iterator pages, and second-touch admission with eight remembered miss keys per shard. No policy is applied to point lookups. All 112 scan proofs and 224 signed object/list checks match.

| Workload | Scan reads, stock → second touch | Following point misses | Allocated bytes | Median CPU |
|---|---:|---:|---:|---:|
| One whole traversal | 138 → 130 | 5 → 0 | 3,841,896 → 3,584,200 | 5.55 → 5.44 ms |
| Three whole traversals | 414 → 357 | 5 → 0 | 11,333,528 → 10,152,152 | 16.64 → 15.30 ms |
| Three fitting 3,072-row traversals | 46 → 44 | 6 → 6 | 1,412,616 → 1,372,608 | 1.63 → 1.68 ms |
| Three narrow 1,024-row traversals | 15 → 15 | 1 → 1 | 447,328 → 446,560 | 1.16 → 1.49 ms |

The long repeated scan benefited; the narrow CPU signal was adverse and short. Fixed first-page admission protected hot points but reread fitting scans more often (52 scan reads), and the first-four policy did not dominate. Treat this as an admission experiment, not a default. Next discriminate lifecycle-driven scans from client listings and test generation turnover before spending budget on a production patch.

[TreePass FAST '27 preprint](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-yang.pdf), §3.2–3.3, uses stable subtree information, not a ghost list. Our second-touch test is a limited application-side comparator to bound the value of reusing observed scan locality. [StreamCache](https://www.usenix.org/system/files/atc24-li-zhiyue.pdf) provides a separate streams-versus-ordinary-reuse motivation.
