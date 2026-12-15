# MA3666: old-version lookup price on DF106/107

Requalified MA3116's approach against DF106/107: actual
checkpointed histories, independently repeated stock arms,
first/middle/last IDs and an absent ID. All selected rows and
errors matched in ordinary and race; the loop also reran the
oracle after a mutable overwrite.

| Persisted versions | two stock medians | projection | stock → projected allocation |
|---|---:|---:|---:|
| 1 | 0.97–0.99 µs | 1.15 µs | 360 → 346 B |
| 8 | 2.77–3.15 µs | 1.38 µs | 2,768 → 346 B |
| 64 | 17.33–20.11 µs | 3.82 µs | 22,032 → 354 B |
| 512 | 122.97–124.78 µs | 22.40 µs | 176,913 → 350 B |
| 2,048 | 532.96–533.62 µs | 69.91 µs | 706,583 → 354 B |

All five pairs beat both stock arms at each width ≥8.
Single-row lookup lost overall, and the wide mutable layer
was mixed to slightly worse despite essentially unchanged
allocation. Not a blanket serving/timing result. MA3684
carries only the checked projection with a small-row guard
to the exact signed/restore/producer and architecture gate.
