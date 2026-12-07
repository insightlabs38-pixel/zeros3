# LR164 complete: correct the footprint before tuning cache admission

**PROMISING capacity geometry, no new cache policy.** Replay the native sharded CLOCK replacement primitive with measured JSON chunk-lane capacities from MA269. The capacity signal matters independently from recency. This is a controlled model with a stable footprint estimate, not actual memory placement, time, load latency, or trace-derived performance.

Two acquisitions, each 96 runs at 65,536 requests per run. Budgets 4/16/32 MiB over eight shards. Patterns: skewed steady, mixed random, one-touch scans and shifting hotsets. First acquisition all JSON; independent holdout is 70/80/90/100% binary by pattern, with independent widths and seeds. Existing binary lanes at these sizes have no surplus from JSON trailing metadata.

| Policy | JSON peak / budget | JSON median miss Δ | Holdout peak / budget | Holdout median miss Δ |
|---|---:|---:|---:|---:|
| Logical count, old capacity | 105.2–135.6% | Control | 88.5–114.8% | Control |
| Honest charge, keep old arrays | 96.0–99.6% | +2.155 pp | 88.5–99.3% | +.674 pp |
| Bounded arrays + honest charge | 86.3–99.5% | +.017 pp | 86.8–99.4% | +.002 pp |
| Same, large entries need reuse | 86.0–99.6% | −.679 pp | 83.7–99.6% | −.957 pp |

Logical charging makes some stock hits artificially cheap by spending uncounted bytes. Resizing the arrays before enforcing cost recovers most of those apparent hits. Large-entry second touch reduced median misses, but the held-out miss-work proxy went up by as much as 8.9%; do not promote that filter without real lookup cost and access telemetry. The binary-only control has exactly identical results for modes 0–2. Mode 3 tracks ghost state in addition to modeled resident budget, and its collisions are part of the model.

The range-based proxy is a synthetic weight, not wall time. Nothing in this experiment changes the paid operating budget or format. Native heap and signed paths are separate MA269 evidence.
