# LR468: grouping LIST reads helps descriptor churn, not the default lane

Three exact modes on integrated DF71/72: key order, physical pack
order with per-row release, and pack order retaining one descriptor.
All ordered creation-time vectors matched on 1,000-row pages.
These are internal verified reads, not signed end-to-end LISTs.

| Page and descriptor cache | Key order | Pack order | Pack order + one handle |
|---|---:|---:|---:|
| Clustered, normal | 0.83 ms | 0.90 ms | 0.89 ms |
| Interleaved, normal | 1.04 ms | 1.11 ms | 1.12 ms |
| Interleaved, configured limit 16 | 2.42 ms | 1.32 ms | 1.11 ms |

At the low cache limit, opens fell from 1,000 to 72 and
allocation from 769 to 429 KB; both sort modes won all seven
pairs. At the default limit, opens did not fall and planning
added ~25 KB. A separate stable-snapshot prototype removing a
second locator lookup gave mixed timings and no allocation change.
Do not group all LISTs or change the default handle policy.
A small, measurable churn precheck under constrained cache
settings is worth independent signed testing.
