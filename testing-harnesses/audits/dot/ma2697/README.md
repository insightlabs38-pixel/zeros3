# MA2697: do not construct unused bundle compressors

Add-on to MA2690. The worker's compressor is private and created only
on its first coded record. A small independent record can use the
existing native DEFLATE path without allocating a standard Go writer;
large records still create the same writer when needed. The generic
pack compressor and on-disk format remain unchanged.

| Controlled export lane | Eager | Lazy |
|---|---:|---:|
| 8 workers, one large record | 2.96 ms / 6.41 MB | 0.91 ms / 1.17 MB |
| 8 workers, small records | 2.76 ms / 6.39 MB | 1.34 ms / 0.42 MB |
| 8 workers, all records | 8.74 ms / 11.39 MB | 8.05 ms / 11.37 MB |
| 2 workers, all records | 10.55 ms / 3.62 MB | 10.49 ms / 3.62 MB |

Four-run medians for record coding, verification and drain into a digest,
not end-to-end snapshot export. Both modes emitted the same actual raw
record bytes for each of four dispatch workloads, with compression on/off.

Three focused and three race checks passed, including canonical export
and the DF89/DF90 snapshot/bundle/restore lifecycle.
