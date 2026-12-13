# Authority-group follow-ups (not patch recommendations)

- Retain MA2763's last-valid offset as the input read boundary.
  A persistent replay marker is unnecessary for this shared-reader
  case; the current verified seal still controls initial restart.
- Raw seal scratch and entry preallocation target independent
  allocations. Default group size, exact entries and real reopen
  are required before selecting a combined patch.
- Legacy per-directory sorting is unnecessary only because a final
  digest sort remains. Noncanonical two-character directories must
  still be opened, and equivalent case-variant file names must
  retain the same multiplicity. Do not remove empty live shards
  without accounting for a concurrent legacy publication.
- Reusing winner maps on reload could exchange peak allocation for
  retained memory after large pruning. Prefer a separate measured
  policy with a post-shrink control, not indefinite map retention.
- A validated seal alone cannot establish that obsolete disk
  frame contents are undamaged. Do not skip frame checks simply
  because a frame loses a liveness lookup.
- Discard works only for fully dead aligned runs; LR813 rules out
  the tested scattered/control layouts. Revisit only if actual
  default-size retention traces show large clustered dead spans
  and fallback scan/verification can remain exact.

For the next locator pass, LR815's packed boundaries are in-memory
only. Keep the whole-run dense fallback first. A sparse dense
exception per unusually wide block could retain the saving with
rare repeats, but also adds a hot-lookup branch. Price that only
after the ordinary and batched probe timings are known.
