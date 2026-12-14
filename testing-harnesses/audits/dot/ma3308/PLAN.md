# MA3308: DF99 stale-plan history retains finished transfer state

DF99 raises authority lookahead to 32. Its recent ring keeps a
whole finished authReplStep, including a descriptor, ordered
chunks, maps and an in-memory authority closure that close()
does not release. Staleness checks read only successful unique
digests and the age window. Compare explicit finished-body
release with storing only the digest slice and terminal outcome.
Keep order, exact stale decisions, retry, CAS proofs, and batch
fallback. Do not change live admission budgets.

Use real signed authority replication into stores with their bases,
over enough objects to wrap the default ring. Count reachable
closure capacity and descriptor/map entries at the retirement
boundary, not process RSS. Compare outputs, per-key versions,
listing order and stats including unchanged rerun; qualify lost
reply, partial failure and mixed native windows separately.
