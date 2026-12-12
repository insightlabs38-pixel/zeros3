# MA2056: exact dictionary workload
Pinned DF80–81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
Same nine public release members over three dictionary/coder policies; LR651 helpers and LR631 corpus.
Mode 1 replaces the needed-gram scan's position tracking with a set of first reachable grams.
Mode 2 reuses the same Go DEFLATE writer for the second program trial within one dictionary
candidate, with a fresh output buffer. Mode 3 combines both. All 108 configurations preserved
exact envelope bytes, ordered base references and copy layouts; stock replays were exact.

| Policy | Writer-only median allocation | Writer-only median wall | Wall pairs won |
|---|---:|---:|---:|
| Window-only | 0.639 | 0.914 | 7/9 |
| Three dictionaries | 0.602 | 0.929 | 8/9 |
| Full coders | 0.577 | 0.890 | 7/9 |

Allocation fell in all nine writer comparisons within each policy. The gram-set change alone
was mixed and does not earn inclusion here. Qualify writer reuse separately and avoid any
generalized writer pool or change to comparator/tie order. This is a local encoder measurement
for the optional dictionary modes, not an optimizer or service throughput claim.
