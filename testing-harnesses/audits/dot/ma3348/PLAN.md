# MA3348: qualify bounded two-stage prefetch selection

MA3344 measured narrower reader work, not lower end-to-end
latency. This clean candidate caches the request's invariant
last frame, skips empty ineligible ranges and chooses up to
eight jobs before fetching any payload. Speculation still
requires two misses; demand still handles every error.
Keep every cache eligibility check and decode bound.
Do not include LR910 grouping or the held span representation.
Require shared program, decoded frame, primed, EOF and
native authoritative byte controls, exact inverse and both builds.
