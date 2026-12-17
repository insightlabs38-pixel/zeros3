# MA4738: full dry-run cost of the offload locator guard

Against the exact DF121/122 engine, compare legacy stock, the
binary sweep and the clean guarded lookup on identical persisted
stores. Hold signed/crash correctness claims to MA4732, and keep
setup and garbage collection out of timed samples.

Test 1 and 513 live manifests (lookup) plus 1,025 (sweep fallback).
Rotate all four arms over eight rounds, with two indistinguishable
binary-sweep controls. Compare exact report and ordered bundle
members, including cohort and byte sizes. Time actual whole dry-run
planning, not application, network upload or a cold OS page cache.
