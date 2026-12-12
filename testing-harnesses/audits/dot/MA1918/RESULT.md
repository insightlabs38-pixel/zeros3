# MA1918: A second sample avoids a false-positive repetitive prefix

Pinned DF79 + MA1907. Actual compressed pack fixtures, fixed catalog
generation, and identical catalog/run digests in all 36 stages.
Modes are the qualified no-memo loop, a 256-window prefix gate, and a
second 192-window midpoint sample only when the first still looks
repetitive. All samples come from the same authenticated read buffer.

| Stage | CPU ms: baseline / first gate / two probes |
|---|---:|
| Authentic packed | 82.45 / 83.13 / 72.63 |
| Repetitive prefixes, varied bodies | 80.68 / 93.92 / 75.43 |
| Mostly sparse, with per-record unique markers | 94.67 / 99.50 / 96.34 |

Four rotated repeats. The prefix-only gate can penalize realistic mixed
inputs and was rejected. A two-probe guard avoids the observed prefix
penalty; authentic CPU variance is not credited to a branch that
usually stays disabled. No robust sparse stage win on this fixture.
