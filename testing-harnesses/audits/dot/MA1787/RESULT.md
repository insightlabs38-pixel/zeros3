# MA1787: held-out shared-content expiry and the cost of pack ownership

The reused-prefix MA1786 candidate on 32 normal signed unknown-length 384 KiB objects per arm. Both order-rotated repeats expire 28 objects through native maintenance and verify whole signed bodies after reopen. The 75% and 90% lanes vary whether the first object publishing shared chunks survives. Native repack separately prices partially live packed content. All five workload lanes used the same direct-pack cap as production except the deliberate zero-cap control.

| Lane | Allocated bytes after GC, incumbent → candidate | Repack bytes written, incumbent → candidate |
|---|---:|---:|
| Distinct | 3,162,112 → 1,720,320–1,724,416 | 1,648 → 1,648 |
| Shared 75%, first owner kept | 1,736,704 → 1,048,576 | 1,684 → 1,684 |
| Shared 75%, first owner expired | 1,728,512 → 1,220,608 | 1,648 → 225,231 |
| Shared 90%, first owner expired | 1,155,072 → 1,138,688 | 1,756 → 344,530 |
| Zero pack-count cap | Equal, 3,162,112 | Equal, 1,648 |

For 75%-shared records, retaining the owning object matters even with the same survivor count; dead records in the owning pack survive until repack. At 90% sharing, post-GC savings fell to 16 KiB, while the selected repack copied ~335 KiB of additional live bytes. Do not promote unknown-length packing unconditionally on the distinct-data result. Benchmark GET after reopen and open-time pack growth separately.

[RocksDB's partitioned blob direct writes](https://rocksdb.org/blog/2026/06/20/blob-direct-write-partitioned-blob-files.html) group by known lifetime/key policy. [ACOS](https://www.usenix.org/system/files/fast26-baron-updated.pdf) streams different objects into managed containers with separate metadata. [S2 segment packing](https://s2.dev/blog/segment-packing) groups small writes to amortize object-store operations. These mechanisms motivate comparing pack ownership and lifecycle, but their assumptions do not make a deduplicated chunk belong to a single ZeroS3 namespace or expiry time.

Test-only. Apply MA1785 then MA1786 generators on disposable pinned source, gofmt, and run the root test with **GOTMPDIR** on ext4: `go test -short -v -count=1 -run '^TestMA1787SharedPackExpiry$'`.
