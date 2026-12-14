# MA2954 · Measure retained heap left in legacy regroup

On exact qualified MA2951, vary only the size of a real many-piece
legacy input while retaining valid objects and physical ext4 group
writes. Force a GC immediately before the command and at selected
durable group boundaries. Record live heap samples, serialized
record bytes, final groups, and signed object equivalence. Do not
time an instrumented command or call these samples peak RSS.

This separates the already-reduced allocation volume from the
remaining all-frames-retained working set. Consider a bounded
two-pass approach only if the measured scaling justifies more
legacy reads and the stricter partial-progress contract. No
memory or validation policy change in this measurement.
