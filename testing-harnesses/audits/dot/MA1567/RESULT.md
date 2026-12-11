# MA1567: copy overlapping LZRC matches in bounded chunks

Compare prefix doubling, a narrow repeated-byte fill, and both.
[Snappy's incremental copy](https://github.com/google/snappy/blob/main/snappy.cc)
and [Zstd's short-offset copy](https://github.com/facebook/zstd/blob/dev/lib/common/zstd_internal.h)
motivate treating self-overlap separately. This Go experiment does
not use their out-of-range/vector slack assumptions. Keep every
write inside the existing checked output extent.

All nine fixtures recover exact bytes and identical final model
state. Doubling dropped median time to .36–.39x for two synthetic
short-period inputs; those inputs put over 52 KiB in overlap
copies. In the six real source/preset inputs only 12–437 bytes
per fixture used overlapping matches. Native times are mixed,
including ~9% slower in one nginx preset lane. Do not select a
global copy policy without an independent natural-workload gain.
