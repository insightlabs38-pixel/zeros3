# MA3372: one-pass age selection avoids the expensive miss

Native published namespace with 192 keys and 960 rows.
Ordinary and race matched plans with and without keep-last,
including exact cutoff ties, legacy times, clock disorder,
and necessary fallback on duplicate/wrapped sequence and
malformed rows. Each archived entry is structurally checked;
only selected typed entries are built in this lab arm.

| Age shape, no keep-last | Stock → one pass | Allocation |
|---|---:|---:|
| Young or tie | 224 → 53 µs | 341,488 → 496 B |
| First old on each key | 227 → 100 µs | 394,512 → 119,568 B |
| Last old on each key | 223 → 105 µs | 394,512 → 119,568 B |
| Last old on 25% of keys | 230 → 75 µs | 354,448 → 29,968 B |

These are fixture medians from the actual planner, not
retirement or whole-store times. Initial mostly sparse aged
rows do not establish the dense case. [MA3373](../ma3373/PLAN.md)
prices zero through eight old entries within each history row
before selecting production code.
