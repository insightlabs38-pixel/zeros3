# LR517: what stays on the critical path after upload optimization?

[Tang et al., PDSW 2025](https://doi.org/10.1145/3731599.3767513) separate
request-rate and transfer-bandwidth ceilings in their S3 roofline. Their
HPC measurements are not ZeroS3 predictions; we applied the separation
to ZeroS3's serialized offload phases. The model keeps the full readback,
counts HEAD/GET and multipart control calls, and holds aggregate link
bandwidth and 64 MiB maximum source buffers fixed.

The result narrows a follow-up: all tested multi-part schedules at
61.8 MiB are tied with stock in this model, while turning that upload
into one PUT removes two control round trips. At 256 MiB the largest
modeled multipart speedup is 2.4% in one 100 ms/800 MiB/s lane; it adds
18 HTTP calls over stock. Lower request counts at 32 MiB parts in
other lanes do not remove a modeled transfer bottleneck. The model
does not include retries, real TCP, CPU, endpoint persistence, data
dependent contention, or measured storage throughput.

[MA1528](../MA1528/RESULT.md) checks the one-PUT tradeoff with actual
production upload calls to a delayed loopback endpoint. Raising the
threshold is **not** selected: the retry retransmission penalty can
consume the control-round-trip gain, with no real provider holdout.
