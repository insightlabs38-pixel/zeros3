# MA3182 · Two-reader libarchive holdout for the local piece budget

The curl replay cut verified raw rereads and cumulative allocation
at 12 and 16 MiB. Check transfer to the independent libarchive release
family with one and two simultaneously-started whole background
readers of an actual reopened archive delta. Keep the cache scoped
to one materialization and never add to the serving cache. Measure
the actual overlapping held payload bytes across contexts, not just
2× the nominal cap. Compare stock, 12/16 MiB and stock control with
real checked-record and exact materialized body evidence. Track
CPU/elapsed as secondary controls, and do not add a default if a
narrow cap buys nothing on this distinct workload or if only an
overly large two-reader footprint benefits.
