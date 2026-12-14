# MA3240: No-observer multipart reachability trial

With no root observer, validate each original part reference once
and put its binary digest in the original live and direct tables.
Do not clone filtered text refs or format a subject unless a ref
is malformed. The observed branch still produces its owned,
filtered list. No reachability checks were dropped.

Both lanes matched the complete result and observer traces on
128 actual engine-typed part slots, ordinary and injected bad
references, with the authority/direct classification exercised.
The sorted part visit, issue ordering and other root categories
are unchanged.

Three-run full reachability method medians on one upload roster
expanded from real seeded parts:
- 128 slots: ~92–94 → 66 µs, allocations 559 → 175.
- 10,000 slots: 5.04 / 2.59 / 5.74 ms (stock / candidate / duplicate),
  ~4.6–4.8 → 1.99 MB and ~40,070 → 264 allocations.
- The 1,024-slot duplicate had large host variability; no detailed
  timing claim for that intermediate size.

This is a scan method test, not whole online-GC speed or persistent
space savings. MA3246 qualifies the clean no-toggle route and keeps
the exact owning observer branch.
