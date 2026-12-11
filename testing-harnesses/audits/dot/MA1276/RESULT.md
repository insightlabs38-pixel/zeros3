# MA1276: separate logical source passes from Linux storage-layer bytes

Standalone owned-file Linux/ext4 control, not an engine benchmark.
For each 1, 16 and 32 MiB file, four interleaved triples started with
file-local eviction and zero resident pages. Read and hash using the
same 64 KiB buffer. For two passes either keep the cache warm or evict
the exact file again between passes. All 36 arms returned exact SHA-256.

| Case, every size and repeat | Logical bytes | Process storage-layer `read_bytes` |
|---|---:|---:|
| One cold pass | 1× | 1× |
| Cold then resident | 2× | 1× |
| Cold then evicted | 2× | 2× |

`mincore` showed all pages resident after the first pass; every evicted
arm in this environment restored zero residency. A second resident
16 MiB pass still took a median 12.03 ms including SHA and copies; the
32 MiB resident pass took 21.99 ms. These timings are controls rather
than targets. The filesystem, kernel, scheduler and readahead behavior
matter. This is not device telemetry or proof that MA1257's application
path saves physical media reads.

Implication for MA1261: 50% fewer source file bytes is an exact
application-level result. For these resident controls it would remove
CPU/copy work but not the second round's storage-layer bytes, because
there were none. Measure an actual offload under verified residency
or controlled cache pressure before claiming a storage-device benefit.

References: [Linux proc I/O accounting](https://docs.kernel.org/filesystems/proc.html),
[`mincore(2)`](https://man7.org/linux/man-pages/man2/mincore.2.html),
[`posix_fadvise(2)`](https://man7.org/linux/man-pages/man2/posix_fadvise.2.html).
