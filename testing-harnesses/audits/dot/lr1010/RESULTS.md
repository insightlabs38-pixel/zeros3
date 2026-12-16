# LR1010: test suffix alignment on donated large Parquet footers

The [Apache Parquet benchmark](https://github.com/apache/parquet-benchmark/tree/fc4c04e7f0de2fe09081e90fd66c8a7608b3633c/footer)
contains authentic anonymized metadata and real length/magic trailers,
not data pages. Four Git-blob-pinned inputs: 1.07MB, 768KB, 16.1KB and 14.6KB.
Thirty-two exact standalone ext4 archives and verified reopened tables.
Use `python3 lr1010/acquire.py && python3 lr1010/experiment.py`.
No Apache binary executes; this is neither a full-file ZeroS3 encode nor
a Thrift or device benchmark. [Oasis, PVLDB 20](https://www.vldb.org/pvldb/vol20/p941-dann.pdf)
helps separate data-path work from metadata fetch; we do not apply its hardware
or query engine claims.

With 64KiB compressed pieces, a 64KiB optimistic suffix intersects two
start-aligned frames but only one end-aligned frame. Actual read calls 2→1,
source 57.9→41.6KB for amazon_polarity and 69.9→40.9KB for reviews.
Completing a cold alternate second request sees 725→684KB / 519→479KB;
with retained decoded chunks the boundary duplicate is already avoided.
Whole footer reconstructs via 17 or 12 reads rather than one; expansion
in ext4 is 4KiB/0 despite independent coding. Much smaller pieces cost
more calls and more space. Tail-only 8B still favors the inline trailer.

This is an authentic large-footer geometry transfer, not evidence of
which hint readers choose or how often metadata is cached. Native
[MA4204](../ma4204/PLAN.md) uses full typed generated files beyond the 64KiB
footer threshold, and will count recipe/source overhead not present here.
