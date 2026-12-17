# MA4744 complete: cache stays over nominal FD limit after a quiet burst

With 80 simultaneous real borrowers, stock retains all 80 open
descriptors on release until a subsequent miss trims it. The control
checks actual ReadAt on released descriptors, not only map length.
The test-only release trim retains exactly 1/4/16 at the configured
positive limit, and 0 when caching is disabled, normally and under
race. The active-borrower peak is intentionally unchanged.

Forward, reverse and concurrent release orders preserve exact data.
A separate multi-reference case confirms an evicted descriptor stays
readable until its final put. The tradeoff is real: forward release
at a limit of four costs four new opens for the next four hot files,
versus zero for the over-limit stock. Reverse release retained the
hot files. This is a quiet FD residency fix, not a request-speed
improvement or a hard cap on active process descriptors.
[MA4750](../ma4750/PLAN.md) qualifies the clean one-stamp variant.
