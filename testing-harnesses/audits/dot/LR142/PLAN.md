# LR142 active: stop a transitive speculative merge from consuming the admission window

Pinned MA216 source 2d388ba146159f7446f51c367fcb1620de738d8d335bf24228ec22df481d6b93,
derived from closed DF45. Edited functions: lab prefetch grouping only.
Hypothesis: a chain of individually cheap gaps can produce an inadmissible
span or turn sparse 4 KiB lookups into multi-MiB prefetch. Keep stock as
incumbent; compare overlapping-only and link/page/budget-bounded merge.
Do not change page ownership, reads, signatures, length validation, disk
persistence or digest checks. No shim opens a socket.

Screen four link/cache combinations over 8 locality/layout + warm/cold
patterns, 5 independent schedules and 3 policies. Compare full served
bytes, network requests and bytes, reservation occupancy and p95. Every
payload is checked against the original extent; only deliberately in-memory
simulation, no native S3 service measurement. Fixed-shape synthetic requests
use pinned engine-source bytes, not a representative access trace.

Independently cross-check a small exact planning model against exhaustive
partitions under two request budgets. Evaluate model and cache traces
separately; a validated cost formula does not validate network prediction.
Do not select a planner on a single sparse case or synthetic timing alone.
