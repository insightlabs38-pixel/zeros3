- A DEFLATE fallback still does legitimate work and cannot be dropped
  based only on high histogram entropy: the periodic controls use it.
- Keep lazy matcher state after a rejected call separate from the
  dictionary context for the next accepted block.
- Next examine DF33's dictionary probes: they repeatedly allocate
  scoring outputs that are thrown away, and each candidate allocates
  a fresh matcher. Any reusable scratch must not alias winning dictionary
  data or streams and must prove exact candidate scores and ties.
