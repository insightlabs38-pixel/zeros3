# LR132: Remote range request ownership, coalescing, and cost

Read October 2026 WaRP for aggregate-vs-tail scheduling, LayoutBench for
service price and layout effects, ACOS for native packed-object heterogeneity,
and Oasis for critical-vs-speculative read-ahead. Adapt the ideas, not their
headline numbers. Compare native ZeroS3 prefetch per pack sidecar,
same-object coalescing, charge only pages this request owns, the combination,
a bounded two-metric partition search with and without byte penalty, and
a capped prefix on oversized admissions. Use a deterministic local fake
HTTP transport, the real ZeroS3 page acquisitions/GETs/replies and exact
body checks. Compare across link/saturation shapes, cold/warm/sparse/clustered
ranges, and actual small pack files in a pack bundle. Preserve exact page
integrity, separate network bytes from GET count, and label simulated costs
and topology explicitly. No published default changes in LR132.
