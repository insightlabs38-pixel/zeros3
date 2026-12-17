# LR1130: where packed repair metadata stops saving physical space

[ACOS (FAST '26)](https://www.usenix.org/system/files/fast26-baron-updated.pdf)
separates writable placement from immutable container sealing, and
chooses compaction by reclaimable dead data. The accepted
[ByteTier](https://www.usenix.org/conference/fast27/presentation/huang)
abstract also separates foreground placement from aggregated background
writes. That suggests keeping DF120's proven loose-file repair before
any optional immutable pack fold, not delaying successful recovery or
assuming the temporary second copy is affordable.

The exact allocation geometry here is synthetic: 1,024 420-byte
manifest records, 64 per pack, 4 KiB blocks, explicit model overhead.
Packing all files reduces the model's data blocks from 4 MiB to
512 KiB, but 16 surviving manifests spread across all packs hold all
512 KiB until repack. If those 16 survive within one pack, the unrepacked
footprint is 32 KiB; loose files retain 64 KiB in either case.
A dense survivor rewrite could use 8 KiB but incurs extra writes and
copy-before-delete headroom. Directory/inode bytes are excluded.

[MINOS](https://www.usenix.org/conference/fast27/presentation/guo)
motivates comparing invalidation classes; only its accepted abstract is
available in this pass. For ZeroS3 the correct invalidation coordinate
is the last protected reference, not object age or repair time.
Require native ext4 geometry (MA4614), clustered and scattered
historical holds, and affirmative manifest lookup/readback before
cleanup. No current lifetime prediction or production default.
