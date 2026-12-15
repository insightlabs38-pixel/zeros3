# MA3946: 12,017 actual source paths temper metadata prefix claims

Same keyed tree and page contents, forced cut + independent key
ownership, checkpoint and snapshot tests in normal/race. Stock,
scratch only (no alias), previously qualified word-prefix only,
and both. Seven paired complete tree-build rotations. Full normal
used 12,017 pinned Go paths; race used deterministic 4,096 subsets.
Each canonical key stream is identified by a digest in the receipts.

| Paths | Stock ms | Scratch | Prefix | Both |
|---|---:|---:|---:|---:|
| Actual Go 1.27.0 paths, unmodified | 7.91 | 11.17 | 8.35 | 9.34 |
| One in seven derived near-1KiB paths | 10.53 | 10.82 | 11.77 | 10.25 |
| Dense 480 B derived hierarchical field | 18.32 | 19.42 | 16.64 | 16.61 |

Prefix won 7/7 on the dense hierarchy, only 3/7 on unmodified
paths, and 2/7 with sparse long keys. Scratch alone lowered
allocated bytes about 0.8%, 1.9%, and 4.5%, respectively, without
a robust time win. Both recovered some performance versus prefix
alone in the sparse-long control, not on real unmodified paths.
Keep the existing clean prefix artifact for long-prefix evaluation;
do not infer a general default or compose key scratch from this.
