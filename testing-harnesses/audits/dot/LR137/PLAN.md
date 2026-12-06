# LR137: Reuse ceiling of existing namespace page layouts
Compare flat V4 object/history and the existing content-addressed object
archive (leaf/internal separately) across native published generations.
Use no-op, early insert, hot, scatter, boundary churn and sequential append
with exact opens. Measure page-byte reuse independent of offsets; candidly
separate an upper bound from real physical bytes and verification/GC cost.
Read modern work on stable tree boundaries and incremental checkpointing.
Quantify an offline packed page sidecar before proposing any format change.
