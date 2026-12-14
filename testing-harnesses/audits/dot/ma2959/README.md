# MA2959 · Shared validation removes wide regroup decode allocations

Native ext4 at 2,048 one-piece and 4,096 97-piece legacy records.
Stock and validation-only paths share an exact parser definition and
retain the same CRC, shape, identity, size and representation checks.
The benchmark comparator uses the unmodified decoder. Owning decode
matched on all 6,144 canonical records; real delta/representation and
shape tests passed. Same final authority tree, group counts/syncs,
reports and 192 signed ranges.

| Fixture | Retained frames allocation / CPU | Direct bounded allocation / CPU |
|---|---:|---:|
| 2,048 narrow | 0.940× / 1.016× | 0.950× / 1.034× |
| 4,096 many-piece | 0.693× / 0.807× | 0.667× / 1.030× |

Allocation fell in all five pairs of each cell. Wide retained CPU
and wall were lower in four of five pairs (paired wall 0.851×);
other timing did not consistently improve. Sampled retained heap
did not change. This is a separate candidate from switching memory
policy, not a normal GET improvement. MA2962 qualifies a clean
version on the existing retained path. Reproduce with `bash ma2959/run.sh`.
