# MA3173 · Shorten retained-version lookup lock without changing the cut

The signed replication descriptor path holds Store.mu while reading and
decoding a persisted history row. Try the same pin-and-read handoff that
ordinary point object reads already use, limited to retained-version
reads. Resolve bucket membership, existing namespace error and overlay
precedence while locked. On a persisted lookup, pin its exact generation
before unlocking; use the original full history decoder and error path.
Do not change version selection, ACL, journal, shape or digest checks.

Use signed queries on actual versioned writes; compare descriptor bytes
and missing-version results. Hold an owned test barrier before the actual
persisted read, then issue a same-key write and real generation
consolidation. Assert the old case holds Store.mu and the new case lets
the writer and consolidation finish while honoring the captured history.
Run normal and race and existing version/replication checks. A controlled
read stall measures critical-section placement, not latency or cache wins.
