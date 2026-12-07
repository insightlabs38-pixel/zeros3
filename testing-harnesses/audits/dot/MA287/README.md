# MA287: sparse-aware local backup hash preview

**LIMITED, no engine change.** Does replacing hole reads with a shared zero buffer improve the full logical SHA-256 verification of a sparse backup file? On stable local ext4 test files, it can reduce bytes copied into user buffers. It cannot remove any bytes from the full digest. A reusable-buffer dense control separates read syscall geometry from extent seeking.

| Warm 64 MiB file | Extent lane userland bytes / query count | Reused dense / extent wall | Stock A/A |
|---|---:|---:|---:|
| Dense | 64 MiB / 2 | .977× / .980× | 1.016× |
| 4 KiB alternating data/hole | 32 MiB / 16,384 | .980× / .995× | 1.010× |
| Sparse islands | .809 MiB / 415 | .979× / .848× | 1.017× |
| First and last allocated blocks | 8 KiB / 4 | .937× / .861× | .955× |
| Fully sparse | 0 / 1 | .978× / .912× | 1.003× |

Every invocation compares the full logical SHA against ordinary byte reads; 128 KiB and 8 MiB panels give independent size controls. The extent probe must fall back to actual bytes when not supported. These counters describe explicit payload reads, not disk traffic or device I/O. The negligible fragmented-wall result despite halving read bytes is why a sparse-looking file is not automatically a good candidate.

Do not deploy this preview as a default verifier. A file's nonzero contents, filesystem support and stable size/view are separate proofs. Filesystems that return an approximate map, compressed storage and concurrent mutation were not tested. Extent policy must retain the same reference digest and handle unsupported systems before promotion. [Reproduction](REPRODUCE.md).
