# Compare existing count-only pricing against pack payload production
The earlier reuse trial showed fewer allocations, not a dependable
time win. The engine already exposes packPriceLen, which uses the
existing DEFLATE/PD pools and avoids building a payload. Try it only
where AuthorityMigrate consumes a scalar cost; keep raw
PriceCurrentStorage behavior and exact selected plans. The count-only
DEFLATE helper does not abort on a rejected whole candidate at the
writer's early size limit, so explicitly test poorly compressible
pieces and the byte-exact boundary cases rather than assuming faster.

128+ KiB random controls can magnify the missing early abort, whereas
archive-sized real release delta pieces may already be small. Measure
both native signed release corpora, exact estimates, replay and
revert. Evaluate bounded counting separately only if profiling
identifies incompressible excess time.
