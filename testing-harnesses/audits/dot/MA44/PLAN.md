# Candidate MA44 scope (prepare for close of MA43)

Systematic pass resumes after DF39 line 80003. Anchor end on a complete auth-body or window-cache boundary after checking current closed source. Distinguish older MA/cache findings from new body-record mechanisms, and do not repeat DF39's already-fixed retired/revived-body behavior or fallback error cause.

- The authority record encoder grows a byte buffer through every hash and varint; compare deterministic exact-capacity encoding and bounded decode reservation separately. Existing checksum, format, error classes and declared-length limits must remain. Avoid proportional eager allocation on malformed early failures; measure valid large pin records, small record controls and accepted count boundaries.
- The body lookup path constructs both encoded shard and full hex filename before every ordinary loose open. Test a single encode and shared prefix with exact filepath parity. Measure allocations separately from native open timing.
- authFiles sorts legacy results before filtering against grouped decisions, appending grouped records and sorting again; consider an unsorted internal legacy enumeration while preserving the ordered standalone caller. Measure disk enumeration separately from merge sorting.
- Cache lock changes are optional only if contention is observed after these inexpensive stages; preserve no-stale-record/fail-closed and reference-generation invariants.
