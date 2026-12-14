# MA3199 · Full-frame shadow preserves graphs but exposes a hidden slow path

Compare loose reads, an all-169-frame shadow read, and identical
loose reads on the exact MA3195 inflater. Every warm graph digest
and option/shortlist/feature hit total matched. No reported encoder
work differed. The shadow served 48–70 actual cache hits per scope
and occupied 532,480 ext4 file bytes versus 1,028,096 loose.

The shadow was slower despite those apparently healthy counters:
median warm allocations were 4.38–5.62× loose; median CPU 9.91–22.76×.
No packed format or default change. The timing is not a comparison
of packed ReadAt against separate opens in isolation.

There are two independent planner presence probes outside the cache
reader: D shortlist and P pair checks stat a loose filename before
speculatively building base indexes/programs. They cannot see the
shadow entries. MA3200 holds the exact same packed frames and routes
only these two advisory hints, capturing the warm-pass base-job
counts to test whether those probes explain the measured cost.

All 54 ordinary and 54 race runs matched. The duplicate loose arms
did not show the multi-fold allocation increase. The result holds
the read-only all-frame variant without the extra presence routing.
