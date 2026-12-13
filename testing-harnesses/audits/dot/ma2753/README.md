# MA2753: sorting scalar victim IDs is not enough

Across 82 native passes, reported groups and final lifecycle
receipts matched. With no victims, both selective algorithms
cut allocation to 2.46% of stock and materially lowered the
held selector time. In actual sparse and dense rewrites,
scalar IDs also halved the held selector time, but whole-path
elapsed rose 11.2% and 11.7%; sparse lost seven of eight.

The scalar-ID/tomb-guard combination reduces that loss but
does not give a sufficient overall win. Keep stock ordering
when an actual rewrite is needed. A narrower follow-up can
check for zero victims and avoid sorting only in that case,
without changing the measured rewrite algorithm.
