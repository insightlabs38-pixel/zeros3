# MA2669: bound the restore pipeline's delivered-digest memory

DF89's restore kept every successfully relayed digest until the namespace
finished, though only the overlap can make an earlier upload invisible
to a later plan's negotiation. With lookahead W, entry k-W finishes
before entry k launches. Its payload must be considered by k's normal
negotiation, so expire that generation before k; preserve the more
recent relays even when an object commit later fails. Point restore still
uses no shared relay state. Publication order and the snapshot witness
rule are unchanged.

In the isolated 4,096-object × 32-unique-digest control at width eight,
the peak live digest set went 131,072 → 256 and bookkeeping allocations
13.98 MB → 34.9 KB; median time 28.6 → 12.0 ms. These are digest-table
metrics, not total restore memory or round-trip savings.

The native pipeline comparison covers widths 1/2/8/64, legacy and paged
descriptors, repeats, conflicts, and snapshot deletion while restoring.
The combined DF89/DF90 bundle lifecycle also passed. Candidate code is
separate from the MA2667 selected bundle.

Base DF89/DF90 integrated engine `fdb3c553890488ad1c9da2f38c94a96513e60944`.
Apply `limit-restore-delivery-retention.patch` with zero fuzz. See the
source pin, exact affected logs and reproducible Go benchmarks.

Four focused and four race test groups passed. Candidate engine before
source-map/producer-stamp regeneration: `61e3ee61ab7d1eb424552c01c63d69a50da5ef47`.
