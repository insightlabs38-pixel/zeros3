# MA3384: transfer ownership of already-verified import components

DF105's signed closure parser allocates new bytes for each component,
checks its full SHA-256, never mutates them, and stages them in a segment.
The generic sink clones arbitrary caller input, useful for other callers
but redundant for this exact path. Add a lab-only call preserving
ownership for small imported components; keep larger loose files,
generic sink, repair and digest validation unchanged. Check segment and
no-segment loose controls at valid lengths, duplicate keys, physical reopen, signed import
durability, injected failures and idempotent replay. Copy costs are
measured independently; do not infer whole-import latency.

The first direct fixture exercised a 1 MiB record and was refused.
Real imports enforce maxPackedChunkBytes (256 KiB) before staging.
The corrected fixtures use only valid imported sizes and also exercise
a multi-flush batch. The original failed receipt is retained.

## Corrected native result
For eight 32 KiB components, stage allocations were 563,328→298,848 B.
For twenty 256 KiB components crossing a flush, 9,487,216→4,243,304 B
(55% less, all four sizing comparisons point the same way). The
no-segment loose control stayed around 50–52 KB. Compare only stage
allocation, not import throughput; wall timing had large outliers.
Exact close/reopen content, duplicate handling, signed import and
fault controls passed ordinary and race. MA3398 takes the narrow
ownership change forward without the lab toggle.
