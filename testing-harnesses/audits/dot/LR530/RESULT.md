# LR530: small integer domains and prefix lists need different paging algorithms

[PRISM, PVLDB 2026](https://kdd.in.tum.de/~riedl/papers/prism.pdf)
uses occupancy bitmaps to skip absent ranges in much wider integer
sets. [RABIT, SIGMOD 2026](https://disc.bu.edu/papers/pacmmod25-wang)
targets durable, updateable bitmap indexes for range queries.
ZeroS3's part-number domain is already small and ordered; a
temporary occupancy bitmap can avoid sorting every candidate
without adding a persistent index or write-path cost. Dense,
sparse, and near-end pages must be measured separately rather
than assuming direct address probes always win.

[S3 ListParts](https://docs.aws.amazon.com/AmazonS3/latest/API/API_ListParts.html)
lists part numbers strictly above its marker and caps each page.
[Multipart upload listing](https://docs.aws.amazon.com/AmazonS3/latest/API/API_ListMultipartUploads.html)
uses a compound key/upload cursor and grouping for general-purpose
buckets. It cannot use a part-number bitmap. Instead, move only
the existing per-upload cursor predicate before sort, and preserve
group suppression and cursor advancement downstream.

The two changes target different costs: MA1608 reduces ordering
work for bounded integers and MA1609 reduces the number of keys
submitted to the comparison sort. Neither adopts the papers'
persistent structures or transfers their throughput claims.
