# LR893: Object-scoped hedge feedback only covers object-local failure

[Amazon S3's guidance](https://docs.aws.amazon.com/us_en/AmazonS3/latest/userguide/optimizing-performance-guidelines.html)
separates throttle observations by prefix, key and bucket. Applying
[server-scoped gRPC feedback](https://grpc.io/docs/guides/request-hedging/#throttling-hedged-rpcs)
without evidence of failure scope lost healthy coverage in
[LR892](../lr892/README.md). Test a narrow object-local quiet period
and require evidence across two physical objects to inhibit other
objects. Physical object IDs are an observed key, **not** an
assumption of distinct upstream partitions.

In the same 512 staggered trials, putting the clustered failed
pages in one physical object gave 12 ms healthy p95 for the scoped
candidate versus 301 ms under scope-blind throttling. It also made
14,528 transport starts versus 20,316 with unrestricted attempt
slots. Split the same failed pages across two objects and the
candidate lost that benefit: healthy p95 again reached 301 ms.

For complete outage, the composed candidate sent 8,704–9,445
attempts depending on grouping, versus 8,209 stock and 28,778
unrestricted. Requiring different object IDs without the local
guard sent all 28,778 attempts when the workload touched only one
bad object. No outage policy made any wins. In the recovery trace,
the composed candidate helped when the failed pages were concentrated,
but not when they were spread over many objects.

These are simulated times on the previously modeled clock. There
is no measured route independence, real request-rate inference,
or default change. A useful native next gate is a signed offloaded
workload with two separate object keys sharing one origin and a
control with equivalent failures confined to one key. Record the
physical-origin requests and independent first-attempt outcomes,
not only the logical hedge byte counter.

Reproduce with `python3 lr893/failure_domains.py`. It verifies the
exact LR892 source and preserves the same completion and jitter
model. All 120 cells are in the receipt.
