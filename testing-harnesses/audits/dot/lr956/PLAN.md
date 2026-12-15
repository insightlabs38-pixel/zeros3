# LR956: actual namespace projection vs sketch discovery budgets

[IBLTs Measure Before They Decode, September 2026](https://arxiv.org/abs/2608.26537v4)
addresses unknown difference size after cold scans. [Practical
Rateless Set Reconciliation, SIGCOMM 2024](https://arxiv.org/abs/2402.02668)
uses incrementally generated symbols. [CertainSync, SIGMETRICS
2025](https://eprint.iacr.org/2025/623) investigates certainty
without the same parameter assumptions. These proposals vary in
snapshot, preprocessing, failure and round model. Do not move
their throughput or extra guarantees to a different engine.

Run ZeroS3's existing projection compare and capture actual
application bytes by operation (in-process peer incl. expected
MAC size, not real network), with independent exact edits, equal
root, lexical grouping and grouped actual hash leaves. Compare
discovery only to an explicit hypothetical 44-byte cell at 1.5×
symmetric-difference capacity with two endpoint images. This
reference does not implement an IBLT, prove successful decoding,
include root/guards/descriptor overhead, or claim end-to-end win.
A cold sketch must inspect both complete current sets; a warm
incremental variant would need measured update and lifetime costs.
Retain current verification, authority and mirror semantics.
