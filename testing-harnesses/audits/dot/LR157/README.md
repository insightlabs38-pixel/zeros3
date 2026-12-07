# LR157 complete: target version equality is not a whole reachability view

**Bounded correctness model, no timing or protocol promotion.** MA249 prevents mixing two known target IDs. The server also consults current, historical, multipart and snapshot roots; those can advance even if the target ID stays the same. Enumerate up to four mutations of five independent kinds across eleven gaps, including a full retry horizon. Compare a returned result to every consistent state inside that attempt, not merely the final state.

| Policy | Coherent | Mixed | Explicitly unavailable | Abstract calls |
|---|---:|---:|---:|---:|
| Stock | 192,487 | 35,819 | 0 | 456,612 |
| Known target version fence | 192,487 | 19,643 | 16,176 | 456,612 |
| Whole-view validation | 12,281 | 0 | 216,025 | 456,612 |
| Whole-view validation + one retry | 24,556 | 0 | 203,750 | 888,662 |
| Atomic view oracle | 228,306 | 0 | 0 | 228,306 |

These are exhaustive **finite schedule counts**, intentionally dense in mutations; not probabilities or claims about real API success. Retry nearly doubles the abstract caller requests in this model and cannot guarantee completion. An atomic-view oracle does not demonstrate a feasible engine implementation. Prefer a native pinned capture of the categories already under a common lock; separately design snapshot-file and underlying manifest lifetime, rather than adding a global retry to inspect. MA251 tests current/history drift with the target ID unchanged.
