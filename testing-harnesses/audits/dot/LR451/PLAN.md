# LR451: bound multipart upload buffers without changing signed transport

Not an implementation or default. The current clean code consumes
an immutable pack/trailer layout once for object identity and again
to allocate/upload every part; each signed request hashes its allocated
payload. Under [Go's RoundTripper body ownership contract](https://pkg.go.dev/net/http#RoundTripper),
request-body closure can lag the request call, so do not hand a part
slice back to a worker pool just because a response returned.

A candidate is an immutable reader-at view of the pre-opened pack
segments plus trailer, with replayable per-part readers. During the
already-required local identity pass, also compute fixed-size part
digests. The [S3 signed payload contract](https://docs.aws.amazon.com/AmazonS3/latest/developerguide/sig-v4-header-based-auth.html)
then stays unchanged; multipart grouping, positive retry, cancellation,
completion, physical object length and existing full read-back SHA must
remain exact. Standalone streaming partition geometry first; don't
touch the shared request runner until the allocation and copy budget
justify it. Charge both source spans/passes, peak client scratch,
memory in server versus client, and any throughput loss, with a
short tail and degraded-concurrency controls.

A future transport trial must also own descriptor lifetime: a replayable
section reader does not by itself keep its underlying file open after an
asynchronous request-body close. Use a body factory with per-attempt
file lifetime (or explicitly reference-count leases), set its existing
known content length, and compare immutable identity and retry bytes
against the current verified buffer path. No weakening of upload
integrity, and no attempt to infer savings from server allocations
measured in the same process as the client.
