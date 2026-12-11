# LR519: throughput samples need in-progress byte visibility

[MA1537](../MA1537/RESULT.md) found that updating the estimator with
only completed requests can miss a concurrent large transfer.
[Polars' December 2026 write-up](https://pola.rs/posts/fast-object-store-reads/)
suggests distinguishing delivered bytes from requests in flight
but does not establish a usable ZeroS3 accounting cadence.

An event model charges independently delivered bytes from four
smooth, stepped, tiny and staggered traces. It compares exact
integrated transfer against report strides of 64/256/1024/4096 KiB
with a 250 ms window. No service or controller changes. For 256 KiB,
the p95 absolute window error was 0.7% constant mixed, 3.4% after
a rate shift, 1.6% tiny-only, and 2.6% staggered. At 1 MiB these
were 9.1%, 20.5%, 1.6% and 11.8%. Batches are exact in total;
accounting quantizes which reporting window gets bytes.

256 KiB requires about 3.4–4.0x more updates than 1 MiB in the
mixed traces, so the question for native follow-up is whether
actual response delivery and lock costs still support it. Do not
feed the modeled estimator into fanout or prefetch policy until
validated against native range reads, phase changes, and retry counts.
