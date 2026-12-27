# Finite-cohort maintenance pricing from actual receipts

All 12 original source packs retired in each control. Cap 2 used six maintenance epochs, cap 4 four; both exercised exactly three pinned epochs followed by explicit backup release. Sum over the per-epoch native receipts:

| Metric | Cap 2 | Cap 4 | Cap 4 minus cap 2 |
|---|---:|---:|---:|
| Original byte-epochs | 2,394,456 | 997,690 | -1,396,766 |
| Native staged/published reported bytes | 149,568 | 149,328 | -240 |
| Sampled stage/publish allocated bytes | 163,840 | 155,648 | -8,192 |
| Actual GETs | 13 | 17 | +4 |
| Actual GET bytes | 71,051 | 168,287 | +97,236 |

A dimensionally explicit conditional comparison: if each epoch has the same duration and original capacity costs S per byte-epoch, provider GET costs G per request and transferred bytes cost E per byte, and if the reported stage/publish write cost is separately W per written byte, cap 4 wins the modeled terms when:

1,396,766 S + 240 W > 4 G + 97,236 E.

The allocated-byte sample is not another independent cost if stage capacity or written bytes already covers the same storage; do not double count it. Actual elapsed maintenance latency, provider request classes, upload verification, compression, concurrent work and duration between epochs are not held equal or monetized here. The result supports an adaptive policy investigation with explicit budget rather than a universally larger cap. Real retention is measured in byte-time, not these equal-duration hypothetical epochs. For a fixed-duration event-driven scheduler, accumulate real monotonic elapsed time between actual provider state changes before drawing an economic conclusion.
