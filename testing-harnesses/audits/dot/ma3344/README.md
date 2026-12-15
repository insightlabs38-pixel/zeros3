# MA3344: archive prefetch scheduling work, not latency

With native 1 MiB published DF103 envelopes (nine frames) and
exact returned bytes, the two-stage prototype removed one
unused speculative compressed payload read from the 4 KiB
single-frame range, 1 to 0. A whole-body read did 8 rather
than 9 speculative payload reads and 1 rather than 2
last-frame searches. DEFLATE performed no prefetch in any arm;
the prototype skipped all nine whole-body endpoint searches.

The intermediate arm (only cache the endpoint/skip wholly
ineligible envelopes) kept all 9/1 LZRC payload reads. This
isolates which change removed speculative work. Ordinary and
race agreed, with the incumbent DF29 exhaustive range tests
as an additional control. These are native work counters,
not wall-clock, disk, or allocation measurements.

[MA3348](../ma3348/PLAN.md) independently qualifies a narrow
version. [LR910](../lr910/PLAN.md) tests adjacent groups separately.
