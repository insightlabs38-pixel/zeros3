# MA1571: physical cold packs and signed reads at 16/64/128 KiB

One actual native cold repack per width, on real curl/nginx tar
prefixes, Go ELF text, and a raw Git archive prefix. Measured
allocated bytes of the cold pack files (including dictionary
copies) before offload. Verify native log on each selected
record. Signed reads after real loopback offload, remote cache
disabled to isolate backing payload. All 372 responses exact.

| Native blocks | Allocated cold pack bytes | Sparse remote bytes | Wide remote bytes | Whole remote bytes |
|---|---:|---:|---:|---:|
| 64 KiB | 3,952,640 | 1,193,465 | 1,674,161 | 3,760,281 |
| 128 KiB | 3,915,776 | 1,661,553 | 1,845,212 | 3,721,500 |
| 16 KiB | 4,091,904 | 645,141 | 1,520,197 | 3,899,652 |

GET counts unchanged per lane. 128 KiB saves 0.9% allocated
space and raises sparse transfer 39%. 16 KiB costs 3.5% allocated
space and saves 46% sparse transfer. With actual paid dictionaries,
16 KiB retained 85 native records versus 86 at 64 KiB, unlike
the more frequent standalone-record fallback in MA1570. The 16
KiB whole-read timing was much slower in this single run; don't
attribute causality until the interleaved cache-on/off holdout.
No change to default or disk format.
