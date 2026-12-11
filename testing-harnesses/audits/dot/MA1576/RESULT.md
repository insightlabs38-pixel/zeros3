# MA1576: split memory caching from persistent cache reuse

Real 16 and 64 KiB cold packs, same release holdouts as MA1572.
Memory cache 64 MiB in both arms. The persistent-cache arm starts
with an empty disposable directory and reopens each lane so the
wide and whole lanes can load pages written by earlier lanes.
The memory-only arm disables disk caching. 800 signed responses exact.

| Width | Whole lane memory-only GETs / bytes | Whole lane persistent GETs / bytes | Persistent disk hits |
|---|---:|---:|---:|
| 64 KiB | 5–7 / 4,751,360 | 34 / 2,555,904 | 134 |
| 16 KiB | 5–9 / 4,882,432 | 36 / 2,801,664 | 127 |

The repeated pattern is request fragmentation, not a reproducible
4x whole-read CPU regression. Persistent hits cut whole transfer
41–46%, but split remaining origin fetches into many runs.
The 16/64 whole CPU ratios were .936/.928 (memory only) and
1.223/1.048 (persistent). One 16 KiB persistent wide run was
an isolated 6.7x CPU outlier; the reverse order was faster.
All whole-lane pauses measured under 4.1 ms; this does not
rule out concurrent GC work elsewhere or prove a tail cause.
Read counts above are for loopback S3, not WAN latency.
