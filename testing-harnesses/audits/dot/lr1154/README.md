# LR1154: size of a range is not the whole resource cost

[Cloud Five-Minute Rule, CIDR 2025](https://vldb.org/cidrdb/papers/2025/p4-duwe.pdf)
separates request cost, caching and latency sensitivity; its reuse
thresholds are not ZeroS3 maintenance defaults. [AnyBlob, VLDB 2023](https://www.durner.dev/app/media/papers/anyblob-vldb23.pdf)
measures provider-dependent retrieval parallelism and throughput.
[Hadoop S3A's vectored reader](https://github.com/apache/hadoop/blob/trunk/hadoop-tools/hadoop-aws/src/main/java/org/apache/hadoop/fs/s3a/S3AInputStream.java)
implements coalescing with bounded range controls. These support
testing more than pages-on/pages-off; they do not select a local
gap, concurrency or memory budget.

[MA4746](../ma4746/README.md) shows two policy reversals. Eight
spread records use 49,280 direct bytes vs 182,480 cached at equal
requests; 24 contiguous use 147,840 direct bytes vs 198,864 cached,
but direct spends 19 extra GETs. For that latter measured pair, the
transport-only break-even is 2,685.5 byte-equivalents per extra GET.
[MA4748](../ma4748/README.md) removes the tradeoff on the tested
contiguous geometry: 147,840 bytes in two authenticated group reads.

For additive independent request and byte prices, joining two
adjacent candidate spans pays exactly when the gap is below the
priced request savings, provided the new range and aggregate
in-flight buffers stay bounded. Ties need deterministic behavior;
a maximum span can make independent greedy joins suboptimal.
Cache reuse, overlap, deadlines and foreground memory are absent
from that additive model. Next test stage: narrow read-only grouped
candidate inside the real staged writer, with exact canonical
pack identities, fallback and retirement gates unchanged.
