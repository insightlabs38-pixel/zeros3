# MA1864: Compact keys and exact stable radix order for packed visits

Helper experiment, not a store throughput result. Model the deep
check's tuple (pack id, physical offset, original index). Use one uint64
key when the offset fits 32 bits, and compare sort or stable byte radix
sort; a larger offset takes the exact old tuple path. Equal offsets and
loose rows retain their original index order. All 150 rotated helper
cases agreed exactly, including ties, loose rows and a large offset.

| 262,144 rows | Old tuple sort | Compact comparator | Stable radix |
|---|---:|---:|---:|
| Packed, CPU-side elapsed | 65.58 ms | 52.65 ms | 5.26 ms |
| Mixed with loose | 58.52 ms | 45.99 ms | 4.94 ms |
| Packed/mixed allocated | 5.24 MB | 3.15 MB | 4.19 MB |

All-loose input did not need any radix pass. The simple oversize fallback
still allocates the packed-key attempt first; at 8,192 rows that cost
about 65 KiB over baseline. These generated orders are selected to
exercise the algorithms, not native lifecycle results. The separate
native Verify benchmark includes ordinary pack-grouped inputs and an
interleaved manifest panel to see whether the helper changes anything
material once record checks and real locators are charged.
