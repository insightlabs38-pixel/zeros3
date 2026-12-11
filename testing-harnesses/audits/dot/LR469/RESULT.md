# LR469: physical metadata locality after ordinary repack

Primary sources: [RubikFS, FAST ’26](https://www.usenix.org/system/files/fast26-huang.pdf), [CloudTS, FAST ’26](https://www.usenix.org/system/files/fast26-zhang-kai.pdf), and [Ceph BlueStore compression measurements](https://www.ceph.io/en/news/blog/2025/rocksdb-compression-ftw/). RubikFS groups by similarity and access temperature in immutable filesystem images; CloudTS separates globally indexed metadata from time-series payloads. Ceph measures compression of metadata in RocksDB, not individual manifest records. None establishes that combining objects under ZeroS3's existing per-record verification is advantageous.

From DF71/72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`, record actual pack offsets on three native 3,200-object stores, before and after ordinary repack, and model reads capped at 16 KiB. Five overlapping LIST page shapes per store/phase; all 18,000 returned objects reopened and read byte-exact, all six states passed deep verification. The model counts record-header-plus-payload bytes and includes bridged gaps. It excludes dictionary access, syscall overhead and actual disk traffic.

| First 1,000 keys after repack | No coalescing | Allow 128 B gap | Allow 512 B gap | Read bytes at 512 B vs necessary |
|---|---:|---:|---:|---:|
| Interleaved tenant ingest | 1,000 reads | 1,000 | 867 | 153,149 vs 100,995 |
| Lexical tenant ingest | 1,000 | 998 | 334 | 362,062 vs 100,989 |
| Rich metadata + retained histories | 1,000 | 1,000 | 893 | 142,863 vs 100,695 |

The two 100-item round-robin and rich-overwrite prefix pages each stayed at 100 reads even with 512 B gaps. Packing exactly the requested records adjacent would fit the large compressed pages in seven windows, but that bound assumes advance knowledge of the query and no other work. Do not generalize coalescing or change pack layout from these measurements. The testable next direction is an explicit maintenance-only layout lane retaining independent digests/codecs, with unchanged-pack, random GET, and pruning controls.
