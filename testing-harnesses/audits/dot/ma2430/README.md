# MA2430: direct multipart XML through signed loopback

Use the clean MA2414 cursor selectors and compare stock row construction with a direct XML emitter behind a test-only switch. Both arms use the same signing, HTTP connection, store access, cursor, error path, page and status; check response bytes and Content-Type exactly, outside timed intervals. Covers ordinary and escaped part lists (short and full), flat, grouped and small upload pages. Metadata is scaled in memory after genuine signed setup; this is not a WAN result, durable large-roster test or authorization change.

## Result
All 3,840 timed signed HTTP replies and warm controls matched full response bytes and content type. Median p50 across repeats: 1,000 parts 1.25→0.62 ms, 1,000 flat upload entries 1.71→1.35 ms, grouped uploads 0.84→0.76 ms. The paired median p95 ratios were 0.64 and 0.81 on the first two. Sixteen entries and empty controls showed no consistent material change. These are same-host loopback times including signing, routing and full response reads, not remote latency or a combined independent gain. The clean qualification removes the experimental switch and preserves stock XML compatibility checks.
