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
