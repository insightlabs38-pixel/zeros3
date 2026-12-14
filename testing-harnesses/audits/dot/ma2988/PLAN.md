# MA2988 · Inline singleton hits after compacting the root roster

After MA2985, separately test LR831's smaller opportunity:
use one 32-bit tag per manifest (empty or unreadable, one q
position, or a per-worker multi-hit slice). Full manifest
verification, exact hit normalization and root identities
stay unchanged. Each worker owns its spill; no shared q
dedup filter or reusable cross-request cache. Test stock
ordinals, tagged ordinals and identical A/A with signed rows,
layouts, damage and concurrent queries. Treat allocation
and elapsed as incremental to ordinals, not to old DF93.
