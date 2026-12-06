# Follow-ups

- The cold function split is independent of recency and dictionary
  content. Hot pointers can be useful, but only with exact eviction /
  invalidation semantics, plus benefit on mixed readers.
- For direct history, keep absolute LZRC positions/model exactly.
  Explore a narrower match-copy specialization and select only if it
  protects warm spans and binary-heavy output; no approximate probe
  or stream changes needed.
- A bounded idle pool may retain a higher floor than sync.Pool.
  Measure at least two GC cycles and data ownership before calling a
  fixed cap an improvement.
