# MA550: measured geometry for unused PLAIN string offsets

**Native census complete; measured allocation and candidate work move to MA552.** Four native Parquet files contain real curl 8.23.0 release paths (4,515) or Go 1.27 standard library source paths (12,017), written independently by DuckDB 1.4.4 and PyArrow 22.0.0. Each writer round-trips the same strings; both emitted uncompressed PLAIN BYTE_ARRAY and no dictionary data pages for these files.

Each of four files matched actual published native ranges at four spans, 96 exact per cell, 1,536 total. At 1/4 KiB all four cells per span had a **16,384 B median** logical allocation-equivalent size for the per-page end-offset array. Eligible touched pages in 95–96 of 96 requests. 4KiB p95 is 16,384 to 32,768 B. At 64KiB the logical median is 32,768 B; whole/long reads are controls for the first prototype rather than part of the first change.

These are row-count times sizeof(int), not observed heap reduction or successful optimized reads; the existing growth strategy could allocate more. The PLAIN BYTE_ARRAY encoder consumes the contiguous canonical bytes and does not index the ends, while dictionary and DELTA paths do. The narrow follow-up will omit that unused index for small native range reads, keep the validated cursor, check identical physical bytes/recipes, and test dictionary, DELTA, fixed and compressed controls.

[Fixture provenance](catalogs.tsv), [wheel identities](wheels.sha256), [native receipt](census.log).
