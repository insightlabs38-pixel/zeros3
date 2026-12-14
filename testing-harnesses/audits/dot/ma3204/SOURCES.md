# Point closure checks versus inventory-wide scans

[CoFS, FAST 2026](https://www.usenix.org/system/files/fast26-wang-li.pdf)
packs precomputed metadata to serve individual lookups without traversing
the directory. The minimal perfect hash is specific to its immutable
container image; ZeroS3 needs no new index here because its point
authority lookup already exists.

[ACOS, FAST 2026](https://www.usenix.org/system/files/fast26-baron-updated.pdf)
separates point metadata operations from periodic inventory and
integrity scans. The applicable distinction is scope: a copy must
prove the content it refers to, not collect a global diagnosis that
its caller cannot see. This does not change ZeroS3's global Verify,
closure checks or durable publication.

[AWS CopyObject API](https://docs.aws.amazon.com/AmazonS3/latest/API/API_CopyObject.html)
defines response and source preconditions. The benchmark requires
the actual CopyObjectResult and a signed exact destination body,
not merely a successful HTTP status. No AWS endpoint is contacted
by the benchmark.
