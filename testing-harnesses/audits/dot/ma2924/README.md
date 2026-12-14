# MA2924 · Regroup no longer needs two whole-index maps

Over seven pairs per ext4 cohort, the complete group-maintenance
component used by Repack improved against MA2909. With no loose
legacy files, median allocation fell from 3,941,776 bytes to 920,
and paired CPU from roughly 3.87 ms stock to 34 µs candidate.
Sparse mixed legacy (32 moved, 64 unlinked) allocated 90.2%
less and wall fell 46.0%; both metrics improved in all pairs.
Dense legacy (8,192 stale files) allocated 18.8% less, with only
modest wall change (5/7).

All migration reports and physical group trees matched, and 288
signed ranges were exact. This measures group maintenance, not
whole Repack or cold device latency. A flat test hash initially
rejected the nested fixture before any benchmark; recursive
hashing corrected receipt validity. [MA2928](../ma2928/PLAN.md)
qualifies the clean option and explicit tomb shadowing case.
