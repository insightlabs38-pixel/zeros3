# MA2764: seal input reuse vs bounded entry sizing

Exact owner diagnostic, over 48 alternating native runs. Eight
reloads per run, and exact roster, tombs, and physical group-file
bytes on all arms. The input buffer is temporary to the reload
and limited to 512 KiB; paths outside reload do not borrow it.

| Fixture | Bytes allocated, stock → combined | Hint allocation ratio | Scratch only |
|---|---:|---:|---:|
| 320 frames / 8 KiB target | 1.44→1.14 MB | 0.832× | 0.964× |
| 14,720 / 256 KiB | 64.7→47.0 MB | 0.791× | 0.940× |
| 56,000 / 1 MiB | 258.6→188.4 MB | 0.772× | 0.950× |

The combined treatment reduced allocation 21–27% in every pair.
Scratch-only lost three of four elapsed pairs in the default
and wide lanes; reject it alone. The wide hint-only timing
regressed in three of four runs here, unlike the MA2759 holdout.
The combined arm did not show a sustained timing penalty, but
four paired rounds are not enough to resolve that discrepancy.
Keep the testable code and run a longer direct stock/combined
comparison before sealing. No format change or product default.
