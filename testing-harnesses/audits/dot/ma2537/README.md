# MA2537: test the source critical path in full replication

Unlike MA2534's single request, this experiment runs the actual signed
namespace replication entry point with MA2522 destination projection.
A controlled test-only source response wrapper uses one-round gzip; the
destination response is unchanged. Compare identical and mixed
metadata-only cohorts, distinct real release archives, plain loopback
and a fixed 7 ms plus independent 5 MiB/s response delay. Seed per-run
destinations with cheap native copies and use A/A/B rotations. Verify
exact status, captured versions, metadata and reconstructed bytes.
Zero payload upload is intentional: isolate the control path. Leave
production transport behavior unchanged.

Result: all 72 pipelines passed the expected skip, payload and history
checks. At independent 5 MiB/s plus 7 ms handler delay, all-hit curl
48→14 ms and CMake 95→17 ms. At 75% hits, curl 95–101→62 ms and CMake
215–216→145 ms. The destination representation was unchanged; source
bytes fell to 5.4 KB / 11.5 KB. Local results were flat or slower.
This test-only wrapper isolates the effect, not real Internet throughput
or a default recommendation. The separately gated server patch is MA2536.
