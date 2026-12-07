# MA509: native ordinal lookup saves bytes on qualified short ranges
**Promising for allocations; keep experimental.** Exact standalone candidate f4801564087be0969ff7707824387f8992e03875fdad3a215a7462fda75481a9 on selected MA493. Targeted index proof compares exact presence, last stored occurrence, deliberate bounded cluster fallback and upper/lower eligibility. Normal producer guard, Parquet byte and parallel tests pass; no root format change. 4,392 native size-sweep reads plus 15,360 other physical ranges, all bytes, root and recipe IDs exact.

* 4 KiB plain 561 allocations go **914,582 → 869,467 B/op** (−4.9%); three fewer allocation events. 128-column Zstd middle saves ~19,768 B/op (−0.3% due to much larger replay allocations); on dispersed cases that width saves 2.0%. The short 16-column control and ≥64 KiB/whole allocated bytes are essentially unchanged.
* Some fixed-offset CPU pairs favor the patch. Large 256/512 KiB controls favor it by similar amounts even though they do not use the index; dispersed width 561 CPU reverses direction (+11.2%, −12.1%). No causal CPU claim based on this run.
* At width 561 the old physical allocation-attribution was about 47 KiB per query. The measured 45,115 B reduction is consistent with (not a proof of) that profile. [MA512](../MA512/PLAN.md) isolates a new writer and a placebo before selection.

[Exact index](raw/index.log) · [physical size panel](raw/sizes.tsv) · [other ranges](raw/cpu.tsv) · [raw](raw).
