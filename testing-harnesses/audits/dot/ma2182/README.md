# MA2182: Duplicate prices within one missing-CDC manifest

MA2179 avoids the second price pass across feature and option construction. This separate experiment looks within the feature pass: for repeated chunk identity and length, reuse the prior compression price only if the actual source bytes also match. Supply a real reclaimed body and verify the original object and every price.

A roughly 1.9 MB body built by repeating a public release fragment gives eight missing raw references, four distinct. The map-backed variant halves all 72 compression calls to 36, allocation rises 10%, and CPU/wall medians are 0.470×/0.468× (all seven pairs). A distinct archive-byte control has thirty missing and thirty unique references: no reuse, +5.7% allocation, mixed but worse median CPU/wall (1.091×/1.048×).

Keep this case as a strong repeated-input lead, not the map-backed default. The next comparison bounds the lookup backing and includes separated repeats. These are pricing-loop timings, not whole-plan savings.
