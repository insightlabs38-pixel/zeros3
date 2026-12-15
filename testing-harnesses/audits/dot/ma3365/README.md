# MA3365: exact point lookups on published history

Native lightweight protection matched each plan, with ordinary
and race controls for absent keys, mixed selection, a newer
overlay, and a tombstone hiding a published row.

| Protected versions on one key | Stock alloc → checked count | Stock medians | Count medians |
|---|---:|---:|---:|
| 32 | 11,024 → 64 B | 16.9 / 10.7 µs | 4.7 / 4.6 µs |
| 512 | 176,912 → 64 B | 121.2 / 112.8 µs | 31.4 / 29.9 µs |
| 4,096 | 1,409,040 → 64 B | 806.8 / 961.1 µs | 214.9 / 223.2 µs |

Four ordinary paired rounds; race used 32 and 512.
When one version was selected, allocation differed by 48 B
and time was mixed. Absent work was effectively unchanged.
This is planning on a reopened published table, not prune
durability or serving time. [MA3368](../ma3368/PLAN.md) qualifies
the standalone narrow point variant, sharing lookup precedence.
