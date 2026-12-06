- The full pack SHA remains non-negotiable. Any future fusion with another
  pass must prove the bytes from the same immutable observation; never
  infer proof from producer metadata, path or remote response.
- Regrouping or coalescing read-index construction is unmeasured. Check
  direct I/O, concurrent writes and cache pressure before interpreting
  file-backed tests as disk or remote throughput.
- The independent lazy header reuse experiments remain archived; prefer
  the version with a full matched timing grid instead of stacking another
  arm by default just to reduce a secondary allocation counter.
