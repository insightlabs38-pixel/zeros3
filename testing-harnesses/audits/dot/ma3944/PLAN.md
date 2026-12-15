# MA3944: isolate metadata leaf dictionary lifetime
Compare fresh per-leaf dictionary, reset retaining backing
structures after releasing every text/map reference, and retained
scratch only when slice capacity is ≤32. This is independent of
prefix and key scratch candidates. Measure allocation calls/bytes
and full tree time over actual repository extension-based types,
one/repeated types, and high-cardinality per-page controls. Verify
leaf dictionary order, exact canonical images and authenticated
roots, sparse edits, and actual checkpoint/snapshot ordinary/race.
Retain no prior-leaf content. No general default based only on
a homogeneous synthetic content type.
