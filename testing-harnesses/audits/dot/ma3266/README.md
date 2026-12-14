# MA3266: Standalone same-range hedge coalescing for DF97/98

Use the [forward patch](sealed-df9798-same-range-hedge.patch) on
engine blob `aa73397937384e88f2646b2417ef8ce3327ffb0d` at
`0fdbf4758`; the [inverse](reverse-df9798-same-range-hedge.patch)
restores that exact source. Result blob `cd577c42b01d5efc852a140a5f90dc27e89dbb69`.

The existing hedge pricing and global byte/slot budget stay
in place. One eligible in-flight GET can serve readers with an
identical object, interval and exact pending-page cohort. The
result is read-only, is removed when the flight completes,
and does not publish a cache page. Original fill ownership,
checksums, response validation, retry policy and store lifetime
are unchanged. No trial switch or new counters in the patch.

In normal and race runs, all 16 clustered readers received exact
bytes from one hedge before the original fill could settle.
The original page was still pending in cache. Failed sharing
fell back correctly, with the same existing retry semantics.
The disjoint bounds, original-wins, closing/drain, official
DF98 matrix and producer checks passed alongside the new tests.
This is not a claim about real-provider p95 or shareability
between different ranges. Reproduce with `bash ma3266/run.sh`.

All 11 focused groups passed normally and under race, both Linux
amd64/arm64 builds passed, and the forward/inverse pair reapplied
exactly. This is an independent audit artifact, not a change to
research/next or main.
