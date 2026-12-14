# LR881 source fit

- [LIT, VLDB Journal 2026, §5 and §9.2](https://link.springer.com/article/10.1007/s00778-026-00968-6) measures update/query costs of separate live/dead temporal indexes, including tombstone cost. ZeroS3's idle skip wants only a minimum or absence, not an arbitrary temporal query, so avoid transplanting a maintained tree.
- [Apache Fluss retention and TTL](https://fluss.apache.org/docs/next/table-design/data-distribution/ttl/) distinguishes eligibility from physical reclamation and explicitly treats expiration as asynchronous. Separate scheduled lookups from actual abort work here too.
- [AWS AbortIncompleteMultipartUpload](https://docs.aws.amazon.com/AmazonS3/latest/API/API_AbortIncompleteMultipartUpload.html) bases eligibility on initiation, not part replacements. The owner implementation's strict UTC cutoff and limit are the experiment's concrete oracle, not inferred AWS backend timing.
