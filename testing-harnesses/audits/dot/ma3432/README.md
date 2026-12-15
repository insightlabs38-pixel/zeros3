# MA3432: exact low-budget optimizer candidate ranking
Bounded insertion preserves the current descending score and
descending order-index tie-break and uses the same base eligibility.
No similarity, retention, index or candidate policy changes.

Six paired ordinary rounds at the default four-candidate budget:
8-object guard control has identical billed bytes; 32 scored keys
5.31→2.72 µs; 128 keys 24.43→9.97 µs; 1,024 keys
235.57→89.84 µs; broad 8,192-key fixture 2.34→0.77 ms.
The broad fixture allocated 1.10→0.59 MB per ranking. These are
candidate ranking call measurements, not whole optimization time.

Sparse, broad, excluded-depth, windowed and ties matched exact
ordered outputs. Native ordinary/race existing indexed scope and
fallback, older base retention and optimizer reuse/revert passed.
[MA3434](../ma3434/PLAN.md) measures unchanged outputs and guard
coverage on a real held-out release before promotion.
