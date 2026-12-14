# MA3143 · Retire donor buffers at their last possible reader

MA3133's capped cache helps memory at the cost of reloading repeated
donors under pressure. Isolate a policy without forced eviction:
ignore singletons, retain a verified donor only for a later matching
diagnostic, and remove it after the final matching physical record is
processed. Skip no authoritative checks, preserve original error and
publication sequences, and keep a local reference for the current
transfer when retiring its cached copy.

Count the deduplicated requested ordinals, not report input rows.
A partial repair failure may conservatively delay reclamation; it
must not fabricate a completion or make corrupted data trustworthy.
Compare every donor lookup with stock on disjoint, repeated and
already-good record sequences. Require existing signed repair,
publication-cut and recoding equivalence before considering code.
Do not infer end-to-end performance from held byte counts.
