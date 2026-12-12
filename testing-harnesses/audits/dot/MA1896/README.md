# MA1896: Qualified DF79 recheck of bounded representation root load

The [MA29](../MA29/) DF33 audit identified both read presizing and bounded
map reservation. This DF79 variant uses the already available fstat
only as a hint for regular 512-byte to 1 MiB roots and keeps the original
limit and full validation. Map reservation begins at eight descriptors
and caps at 4,096. No metadata encoding, cache policy, or data proof
changed. The original MA29 read strategy remains a distinct comparison.

[MA1892](../MA1892/) used valid native TAR roots rather than large
synthetic-only roots: with 16 and 64 descriptors, loading allocated
31–34% less, 255-byte root unchanged. Exact remarshal and full Verify
results matched. This is not a whole-request latency claim.

Four focused and three race checks pass, including real signed ranges,
canonical format, and virtual-component lifecycle. Both Linux builds
passed; producer sums and exact zero-fuzz source are recorded adjacent.
