# MA3093 · Retention behind a cut commit queue

A DF94 size cut takes batch[:n:n], leaves batch[n:] with the original
backing array, and signals completed callers without clearing prefix
slots. Once callers release their own references, investigate whether
a remaining queue tail still keeps completed records and payloads
reachable. Use a real Go GC witness, preserve all tail contents, and
include a forced-reallocation control. This is a reachability model
of the exact slice operation, not a measurement of production dwell
time or process RSS. Advance only a separate clear-after-signal patch
with grouped durability/failure tests if the condition is verified.
