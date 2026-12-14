# MA2991 · Guard physical manifest scheduling with bounded local churn probes

MA2990 reduced native descriptor opens by roughly 98% on an
interleaved store but did not help clustered writes. Sample
four contiguous 64-entry windows in the original request order
and simulate the existing eight-handle cache. Schedule by
pack/offset only when two windows show strong, repeated
descriptor churn. Skip the estimate for short queries,
remote packs or on-disk locator runs. Location hints never
replace the actual read, fallback, or content proof.

Compare stock, always-sort, guarded-sort and precise A/A
on native clustered, interleaved and partially interleaved
stores. Check actual opens, treatment arm decisions and
every signed row. Initial mechanism study, not a recommendation
to enable guarded scheduling without qualification.
