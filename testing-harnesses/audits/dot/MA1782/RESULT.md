# MA1782: which normal uploads create loose chunk shards?

Pinned DF79 stock engine. Each scratch lane uses signed HTTP PUT with deterministic distinct payloads; repeat twice. Expire 87.5% via history prune and native applying offline GC, then reopen and verify an ordinary exact signed 4 KiB read from every surviving object. Only the named control forces small-object segments off. "Unknown" is a normal signed body supplied without a declared content length.

| Cohort | Initial loose chunks | Loose survivors | Directory allocated bytes before and after GC | Total allocated before → after |
|---|---:|---:|---:|---:|
| Default, 512 × 16 KiB | 0 | 0 | 4,096 → 4,096 | 8,716,288 → 9,035,776 B |
| Default, 64 × 384 KiB known-length | 0 | 0 | 4,096 → 4,096 | 25,305,088 → 25,370,624 B |
| Default, 64 × 384 KiB unknown-length | 434 | 59 | 2,621,440 → 2,621,440 | 28,827,648 → 6,045,696 B |
| Forced loose, 512 × 16 KiB | 512 | 64 | 2,990,080 → 2,990,080 | 13,606,912 → 4,530,176 B |

Forced-loose total shows first repeat; second differed by 8,192 bytes. The default known-length control's pack/segment retention after ordinary GC is a counterweight: it avoids the directory cost but does not reclaim dead records within partially live packed units until maintenance rewrites them. The one physical state is not a claim that packing always saves space after expiry. These totals use st_blocks by entry, not a before/after disk-wide free-space delta; results depend on filesystem.

No engine changes. Run the test at the pinned DF79 root with `GOTMPDIR` on ext4: `go test -short -v -count=1 -run '^TestMA1782NativeLayoutCohorts$'`.
