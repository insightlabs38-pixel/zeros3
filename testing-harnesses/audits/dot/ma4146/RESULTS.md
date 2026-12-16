# MA4146: sparse full-key Zstd heads save memory, timing is conditional

Native continuation of [MA4144](../ma4144/RESULTS.md) on the same ten
official generated frames and four no-model controls. Compare the dense
head array, exact-key open addressing, a Go map and alternate exact-key
placement. None changes original hash-bucket width or keys. Combined
arms use the earlier history, ring and unit-reader factors. Two rotated
ordinary rounds; race is behavior only.

| Fixture | Bounded factors + dense heads | + open table | + Go map | + folded table |
|---|---:|---:|---:|---:|
| cURL 96 KiB | 17.77 MB | 3.09 MB | 1.15 MB | 3.09 MB |
| nginx 96 KiB | 17.88 MB | 3.20 MB | 1.28 MB | 3.20 MB |
| cURL 384 KiB | 20.71 MB | 12.32 MB | 5.00 MB | 12.32 MB |
| nginx 384 KiB | 20.63 MB | 12.24 MB | 4.37 MB | 12.24 MB |

For the 4 KiB controls, open addressing reduces roughly 16.8 MB with
the bounded dense arm to 0.11–0.13 MB. Maps consume less space at
96/384 KiB but had slower ordinary medians than open addressing in
all four comparisons. Folded placement did not consistently
translate its earlier probe count gains to elapsed wins; leave held.
3 MiB allocation is unchanged, but timings are not stable enough
to clear general dense-path overhead. [MA4164](../ma4164/PLAN.md)
compares a narrower one-dispatch loop before seeking a clean
sparse-head patch. The [clean initial qualifier](../ma4160/PLAN.md)
intentionally does not include any sparse-head mechanism.
