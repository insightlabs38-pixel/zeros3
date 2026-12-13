# MA2546: compose independently qualified unchanged-wire changes

The closed DF86/87 root has the same exact test inputs as the preview.
Start from sealed MA2527 and compose typed dispatch, direct current-roster
construction and canonical digest reuse. Do not include experimental
gzip, response projections, or new storage state. Repeat only interaction
checks through actual signed clients, plus authority and verification
controls. This is tested code for audit/dot, not an upstream merge.

Result: six focused and three race groups passed, including exact
native negotiation for lowercase and uppercase rosters, replication
overlap, directory conditions, authority export, and DF87's logical
damage comparison. Code-only composition blob:
7deb17ded503057da5fe971f954a53d35aba2b47. The separate sealing pass is
MA2549; this result does not claim regenerated metadata.
