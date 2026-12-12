# MA2284: exact small-context partition
Pinned read-only DF82/83 `0796cc9e`, engine `649a7525`, Go 1.27/amd64. The experimental path counts eligible training/holdout descriptors, then copies into two exactly sized arrays in source order instead of first allocating one array sized for the entire batch. It retains the digest partition and pricing.
Six rotated stock/experiment/stock rounds per lane, 54 trials. Each matched context SHA and read count: small and mixed used a 16 KiB context after 756 reads; large-only returned no context and made no reads. The small lane is native DF83 JSON, larger records are overlapping windows of a pinned nginx release TAR. Ratios are medians of paired candidate/stock ratios against each stock label.

| Lane | CPU | Allocated bytes |
|---|---:|---:|
| 1,024 small | .955 / .975 | .980 / .980 |
| small + large | 1.068 / 1.026 | .905 / .905 |
| 8,192 large | .396 / .415 | 0 / 0 |

Large-only saved one 393,216-byte allocation and roughly 11 microseconds in this planner invocation; not a whole-stage result. Mixed CPU moved in the wrong direction, so leave the general two-pass partition experimental. The large-only gate is a separate candidate if it can be enforced without scanning mixed batches twice. Run from the audit harness root with its pinned-source, Go and fixture setup: `bash ma2284/run.sh`.
