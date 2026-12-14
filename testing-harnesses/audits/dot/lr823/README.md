# LR823 · The simple zero-live fast path beats building a global projection in scope

Twenty matched synthetic visibility cohorts reproduced every
deciding frame and tomb with all scans preserved. In the repeated
history case, the zero-live-group guard eliminated 61,440 of 65,536
point checks with no extra winner walk or payload; a sparse
offset merge could reduce the remaining checks to 256, but paid
one pass over every deciding digest, including unrelated groups.

In spread churn, at 1% live, sparse offsets required about 2.6 KiB
of payload versus 803 KiB for a per-byte bitmap. Both still scanned
65,536 global locations with no unrelated inventory, or about
590,000 with the unrelated holdout. Those modeled work counts
argue against a broad projection. The cheap zero-live guard
does nothing useful for partially live groups and is scoped to
fully superseded sealed groups.

[MA2932](../ma2932/PLAN.md) tests that narrower path on native
repeated generations. Raw results contain work counts, not
throughput. Sources: [PLAN.md](PLAN.md). Reproduce via
`node lr823/model.js`.
