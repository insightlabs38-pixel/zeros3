# MA1182: applied tier moves remain dominated by copy and verification

Measured the unchanged DF69/70 mover with timing-only instrumentation
on real stores carrying essentially the same 25.2–25.3 MB. The one-large-
object fixture actually seals two packs; the other cohorts were 32 and 256.
27 signed reads, exact existing-target retry and deep validation passed.

| Actual pack count | Planning + source lookup share | Copy + sync CPU median | Stage verification CPU median | Allocated bytes median |
|---|---:|---:|---:|---:|
| 2 | 0.02–0.15% | 13.8% | 71.3% | 5.19 MB |
| 32 | 0.12–0.21% | 38.8% | 45.5% | 78.73 MB |
| 256 | 0.63–0.96% | 62.1% | 14.7% | 441.32 MB |

These are exclusive named stage measurements where instrumented; the
total includes opening, other publication/directory work, and cleanup.
The CPU spread is large. For 256 packs, source+plan remains under 1%
in all three runs and final locator reload takes about 1–3% CPU.
The all-pack planner optimization is useful in dry runs, but accelerating
applied source lookup is not the next bottleneck at this scale.
Lead with measured buffer reuse and price verification workspace reuse
without removing any checks. No claim about SSD performance or skipping
any durability barrier.
