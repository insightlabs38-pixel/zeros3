# MA1371: repack worker-count control

Base: DF71/DF72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`. Repack two clones of each sealed input with maintenance workers set to 1 or 2. Controls use 1,200 objects, two body widths and two starting body seeds. All 9,600 object reads were exact and all eight reopens passed deep verification.

| Payload | Seed | Raw roots (either setting) | Manifest bytes | Pack bytes |
|---|---:|---:|---:|---:|
| 1 KiB | 0 | 0/1200 | 91,802 | 734,596 |
| 1 KiB | 500 | 0/1200 | 92,013 | 735,469 |
| 4 KiB | 0 | 1199/1200 | 101,988 | 1,997,113 |
| 4 KiB | 500 | 1198/1200 | 101,966 | 2,004,836 |

Workers did not change these counts or byte totals for identical inputs. Changing the payload seed did not reproduce MA1367's narrow raw majority failure (218/1200 raw). Cross-run inputs also differ in names and manifest bytes generated at write time; the large difference is not attributed to worker count or the tested seed. This control does not compare CPU time or assert pack identity. Keep testing same-clone comparisons; no product change.
