# MA220: Fold repeated verified bundle-manifest rows on import as well as export

MA171's bounded inventory is already selected for bundle export and
base planning. Full, ordinary delta and changes-only readers still
append all validated occurrence rows before sorting and deduplicating.
Pass their verified manifest rows (including shared base manifests)
through that same bounded inventory. Keep explicit raw occurrence
totals and existing occurrence/length/shas/transport proof and callback
order. Defer a contradictory length until inventory finalization,
after the normal manifest validation sequence.

Compare 5 native requested-use shapes over random and rooted compiled
ELF bytes, 3 bundle formats, stock plus fold, six rotating pairs.
Read actual native output from sealed snapshots and compare exact
digest record plans, exposed stats and final proof rather than only
successful parse. Follow with 16,384 occurrences in all-unique,
early-only, late-only and half-diverse prefixes. Preserve allocation
cost of the >8,192 unique map-to-sort fallback. Check inventory data
on both probe thresholds under race and test full/delta changes-only,
native malformed-fixture refusal and crash containment on exact code.
