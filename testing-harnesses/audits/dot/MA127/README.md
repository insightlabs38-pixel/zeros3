# MA127 complete: allocate pack state only when the path needs it

**MA127_EFFECTIVE, audit-only.** Select lazy stdlib-writer construction plus a coallocated unsigned 16-bit prepared dictionary index. The default DF44 prepared small-record writer need not allocate the unrelated stdlib state. On a worker's first actual stdlib fallback the old writer is initialized once and reused. The prepared dictionary index stores position plus one, bounded by 32,768, so both arrays can halve their width without changing the zero sentinel or chain ordering.

| Controlled setup | Stock B/op | Selected B/op | Median paired time |
|---|---:|---:|---:|
| Fresh small-only worker, 12 records | 804,712 | 56,552 | 0.359× |
| Fresh preset worker, 12 records | 1,049,922 | 203,456 | 0.565× |
| 16 KiB dictionary construction | 196,688 | 98,384 | 0.846× |
| 32 KiB dictionary construction | 262,224 | 131,152 | 0.910× |
| Fresh mixed fallback worker | 1,199,664 | 1,199,664 | 1.024× |

Five alternating rounds on one core. With 48 retained small-only workers, three GC-isolated trials gave median live heap deltas 37,491,840→1,579,856 B (35.76→1.51 MiB); 48→0 stdlib writers were allocated. This is collected retained state in a controlled fixture, not process RSS or a promise for shared pools that already exercised fallback.

Seven physical packs matched across stock and selected in bytes, checksum, and codec distribution after deep verification: 672 data records plus the matching preset/block dictionary copies. Includes actual native records, mixed fallback, and DF44 toggle. Shared context workers, focused race, affected DF44 root tests, vet and CGO-disabled trimpath build passed. No source/pack format pushed outside audit/dot. No full root-suite rerun.
