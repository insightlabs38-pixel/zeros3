# MA1555: run a single missing-page fetch inline

The owning remote reader already waits until its fill runs finish.
When only one contiguous run is needed, call it directly instead
of starting and joining a goroutine. Other waiting readers still
see each page as soon as it settles; multiple runs keep independent
workers. Existing cache policy and verification are untouched.

Native test-only mock transport: all 192 valid signed range client
reads matched returned contents, GET counts and transferred bytes.
The single-run 4 KiB and 64 KiB cells cut two allocations each
(91→89 and 103→101). Median mock wall was 26.7→13.4 µs and
46.5→29.0 µs, with a very noisy 4 KiB baseline outlier; no actual
WAN speed claim. At 1 MiB timing was mixed. Use the exact pending
ownership and real-endpoint qualification before picking this.
