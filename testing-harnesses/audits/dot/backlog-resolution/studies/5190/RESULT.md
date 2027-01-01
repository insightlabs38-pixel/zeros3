# Exact scoped standard-library HMAC reuse: positive reference
Both actual native receipt sets (7,932/7,954 chunks) were used. All 10,240 finite coded symbols byte-identical to the exact 5186 stock implementation, all ten complete reconstructions exact and 12 wrong-count/digest/symbol refusal controls. Five paired runs, each ten actual full reconciliations, alternating arm order; Go 1.27.5, concurrent native compile makes wall descriptive only.

| Median across five pairs | Stock | Scoped reset/reuse | Reduction |
|---|---:|---:|---:|
| Process CPU | 11.447 s | 4.948 s | 56.8% |
| Wall | 9.155 s | 4.365 s | 52.3% |
| Cumulative allocations | 1,667,988,224 B | 538,163,312 B | 67.7% |
| Allocation count | 25,048,557 | 13,279,564 | 47.0% |

No alternative hash construction or shared per-session state; exact HMAC-SHA256 domain and seed preserved. This is a standalone reference (not native acceptance); native 5187 is still finishing qualification. A coherent independently qualified successor can attach scoped reuse to exact 5187 once accepted. Typed event-heap changes are tested separately at 5191.
