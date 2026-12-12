# MA2238: Hold out real release archives for bounded bundle proofs

Pinned, already compressed nginx and zstd release TAR.GZ histories. Use the same clone, grouping policy, fixed 4 MiB bundle target, pack bytes and independent remote verification for each arm. All 30 apply trials matched stock sparse-stub and sidecar digests. The latest and all retained original compressed archives read back with their exact bytes or SHA-256 after reopen.

| Corpus | Buffered single / extended | Logical local pack bytes stock / singles / extended | Extended paired wall |
|---|---:|---:|---:|
| nginx | 1 / 2 objects | 19,752,085 / 15,899,173 / 4,942,879 | 0.946× |
| zstd | 0 / 0 objects | 37,808,720 / 37,808,720 / 37,808,720 | 1.020× |

nginx includes a real small three-member bundle (plus one singleton); extended local bytes fell 75% in all five pairs, and peak retained proof backing was 10,368 bytes. The larger zstd source objects exercise the existing fallback; bytes are unchanged and timing is noise with no selected object. Every arm performs the same whole-origin readback. This confirms a guarded low-I/O path beyond synthetic grouping, not a blanket upload speed guarantee.
