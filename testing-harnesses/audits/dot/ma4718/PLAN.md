# MA4718: reuse pack read scratch in the signed commit verifier

Follow the native fresh profile, which attributes about 95% of sampled
allocations to packed record reads. This test-only variant lets each
worker own one handle with scratch, borrowed bytes used synchronously
before the next read. Existing serving FD mode preserves the normal
verification mode; no deferred hash, layout or write policy changes.
The separately allocated virtual branch keeps its original behavior.
Use the same exact signed mixed holdout, isolate fresh/rerun, preserve
per-record and whole checks, and test both ordinary and race.
