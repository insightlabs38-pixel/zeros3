# MA3140 · Measure program-cache interference from a real optimizer pass

MA3125 exercises repeated background reads directly. Actual optimizer
passes reuse whole materialized sources, and some use private ReaderAt
contexts without the compiled program cache. Run the real read-only
optimizer between signed foreground replays so native source loads,
program admissions and post-pass cache effects are separately counted.
Within each fixture, use the same plans and returned bytes in shared
and probe-only arms. A plan that does not touch compiled programs is
a null result, not evidence of interference.

Use XD and segmented windowed materializations under both tight and
fitting budgets. Hold a policy change absent real-work interference.
This is a focused trace, not tail-latency or memory-budget qualification.
