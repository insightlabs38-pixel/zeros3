# MA4894: native envelope coalescing for many small items

One clean DF123/124 producer stamp, superseding the standalone MA4886
patch for this shape. Do not stack patches. The handler still captures
and validates all items and its existing budget before any reply
publication. For a wide envelope with at least 64 items and no body
above 4 KiB, coalesce output within a bounded 32 KiB buffer. A handful
of large items stays on the MA4886 direct writer; below the wide
threshold, retain the original buffered encoder.

[MA4890](../ma4890/RESULT.md) found that 768 tiny signed items produced
2,306 application writes with direct streaming, versus 16 after
coalescing. Against sized buffered controls, ordinary allocations
were 8.253 to 5.036 MB and median wall 10.273 to 8.123 ms.
This is a local fixture, not a broad network or default claim.

Ten ordinary and ten race groups cover exact H1/H2 bytes, independently
signed many-small fanout, no coalescing on a mixed-size unit fixture,
bounded short writes, original legal/refused batch limits, older-peer
fallback, and retained descriptors. Five focused retire-all groups
passed. No upstream branch change.

Both Linux builds and independently byte-checked forward/inverse
patches passed. See [capacity recovery](RECOVERY.md) for the one
arm64-only retry; the completed checks were reused.
