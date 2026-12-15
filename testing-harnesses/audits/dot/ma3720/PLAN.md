# MA3720: reuse one checked ZIP skeleton within a cold clipped read

ZIP table parsing structurally validates every per-entry skeleton. The first
partial DEFLATE restart can parse its skeleton again in zipSeekOf, even
within the same call. On a cold table and at most 64 KiB of output, borrow
one already-checked predictive skeleton for the first clipped multi-unit
entry; do not retain it in the ZIP table cache. Preserve the original
derived-seeker cache lookup, index verification, and ordinary repeated
parse fallback for every other entry. A zero-length, raw, whole, or warm
table path should not borrow anything. No on-disk or signature changes.

Compare A/B/A on actual clipped Pydantic and SQLGlot wheels, fresh derived
cache versus warm, with exact source output and a raw control. Track reuse,
fresh parses in the seeker, allocations and time. A pointer retained by
the existing seek cache is an existing budgeted owner, not a claim that
the same skeleton can be kept on every table.
