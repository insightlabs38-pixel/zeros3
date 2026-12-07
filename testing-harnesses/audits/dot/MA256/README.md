# MA256 complete: quantify cache refill after a wire-identical refactor

**Keep MA255 unselected.** Regenerated the candidate's producer identity table using the official DF45 tool and verified the regenerated implementation. Base and candidate used unchanged native fixtures and exact graph output against cache-disabled controls. Each fresh candidate and stock run received a private clone of the same closed seed. Original executable unchanged within each arm.

| Native workload | Warm stock → first changed graph time | Warm option hits → refill misses | Candidate new files / bytes |
|---|---:|---:|---:|
| DF24 development | 85.9→312.4 ms | 18→18 | 38 / 233,328 |
| Independent text/move/shared holdout | 80.3→356.0 ms | 31→31 | 54 / 256,150 |

Median of five interleaved clone pairs per cohort. Same graph hash in all phases, zero base writes, all cold candidate entries restored to full reuse on the next run. Real holdout had zero shortlist hits on first rebuild versus ten warm; it needed six estimates instead of zero. This measures graph construction/generation, not full optimize wall or shipping cadence. Kinds that fall back to executable identity also naturally miss when a binary changes; the six additional tracked producer IDs are the reason a transport-only edit broadens that refill.

Keep the official lineage guard intact. Adopt a transport refactor only alongside a planned cache cold start or a separately audited architecture that distinguishes stored envelope code from semantic producer identity.
