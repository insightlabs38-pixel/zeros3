# MA1489: qualify compact restartable-block table metadata

Keep the validated packed lengths/digests in their existing byte buffer, and compute a compact payload-offset table. Up to eight offsets are inline; larger tables use one allocation. No format or limit changes. Whole-record callers own their input throughout the decode; local spans own their header buffer; remote spans use the already-verified immutable read index. All existing length, tiling, header and block-digest checks remain in place. No new decoded buffer is reused across requests.

Against pinned DF71/72, the per-range allocation count fell **14→11** in all four actual verified local lanes: blocked DEFLATE and LZRC, 4 KiB and 64 KiB ranges. Median total allocation examples were 28,088→27,880 B for DEFLATE 4 KiB and 89,717→88,741 B for LZRC 64 KiB. The byte figures include the workload mix; they are not the table-retained size. [MA1484](../MA1484/RESULT.md) isolates the table savings. Some timing lanes were noisy, so this is an allocation recommendation, not a signed throughput claim.

Five selected tests passed normally and under the race detector. The signed fixture served 210 exact bytes-checked range responses per mode across both codecs, including short and cross-boundary reads. The other lanes verify whole reads, reopen, local spans and remote spans against an in-process origin, plus unchanged producer keys. Both Linux architectures built. Zero-fuzz application reproduced all tested source files exactly.

Apply [block-table-offsets-df7172.patch](block-table-offsets-df7172.patch) at the pinned revision. It includes three mechanical compatibility updates to existing tests. The separate fixture and benchmark accompany the receipts.
