# MA2844: real pack index workers confirm the wide-to-tiny cost

The three candidates and stock loaded the same valid physical packs
and matched every checked locator row. The 96-row fixtures were
native sealed files, not synthetic detector calls. Each fresh armed
process used one standard index worker for its sequence.

| Actual worker load | Trim CPU | Inline CPU | Demand hint CPU |
|---|---:|---:|---:|
| Fresh 96 rows | 0.975× | 0.918× | 0.909× |
| Wide then 96 rows | 0.755× | 0.857× | 0.982× |
| Wide then 4,096 rows | 0.968× | 0.939× | 0.919× |
| Wide rows only | 1.005× | 1.003× | 1.117× |

Trim won all six wide-to-tiny native pairs, with about 664 bytes extra
allocation over 320 tiny loads (~0.4%). The wide-to-mid trim did not
consistently win and allocated 42% more in that lane. The hint regressed
every wide-only pair. The exact check never substitutes a fingerprint
for a full repeat comparison. [MA2846](../ma2846/PLAN.md) limits the
clean candidate to small packs before qualification.
[Paired evidence](raw/summary.json).
