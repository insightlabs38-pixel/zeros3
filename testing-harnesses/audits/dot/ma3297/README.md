# MA3297: Unrelated stubs caused repeated local config opens

A live offloaded peer turns on the process-wide remote planner.
A second local store without a remote config incurred an attempted
config read on every signed GET and two during deep Verify. For an
uninitialized client, adaptive read-ahead already uses the default;
a lookup-only query removes eager construction from both planners.
Actual remote plan flush and demand paths still initialize normally.

| Local fixture activity | Stock before | Lookup-only | Stock after |
|---|---:|---:|---:|
| Eight exact signed GETs | 8 | 0 | 8 |
| One full deep Verify | 2 | 1 | 2 |

Without a peer all counts were zero. A cold peer with real offloaded
packs created its client exactly once in all three arms; two signed
range/whole reads matched and the 16 MiB measured warm window stayed
identical. Both lanes matched 38 signed readbacks each across all
checks, and the DF23/97/98 remote groups passed normal and race.
The remaining Verify access is its existing-fill barrier. MA3300
checks that barrier separately; this trial does not change it.
No throughput or provider transfer claim.

[Ordinary](raw/focus.log) · [Race](raw/race.log)
