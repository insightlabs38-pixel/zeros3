# MA3150 — reproducible bounded scrub diagnostics

Exact current owner. Retain the smallest 256 diagnostics in the existing
pack/offset/kind report order, adding ordinal and detail only as tie
breakers. A bounded max heap keeps the same output budget while avoiding
dependence on which pack callback happened to run first. Unlike stock
count-first-then-sort, the prefix is canonical before any caller reads it.

Both ordinary and race passed 32 independent shuffled comparisons and
16 full scrub runs at 1/2/4/8 workers, with 378 total diagnostics,
256 reported, 495 indexed records, and exact bounded/resume coverage.
Stock reported the same totals but chose a different subset in 4/4
observed worker configurations in each phase. This does not mean every
stock run differed from every other run. Capped reports remain
ineligible for targeted repair. Existing native repair controls pass.
No healthy-scrub CPU, new cursor, or weakened verification claim.
