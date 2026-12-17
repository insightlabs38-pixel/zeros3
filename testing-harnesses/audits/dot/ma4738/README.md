# MA4738 complete: guarded locator on the full offload dry-run planner

Exact DF121/122 stock engine, real cold pack with 65,536 records,
a persisted locator and identical plans. Keep all normally required
root validation, pack candidate processing, cohort/group decisions
and the one local metadata pack. Four plans per timing sample,
eight rotated samples. Arms are legacy stock, binary sweep, guarded
candidate, and identical binary sweep. No upload executes here.

| Live manifests | Legacy ms | Sweep controls ms | Guarded ms | Guarded vs both |
|---|---:|---:|---:|---:|
| 1, direct | 31.21 | 32.77 / 33.73 | 0.35 | 8/8 |
| 513, batched | 44.41 | 44.01 / 44.06 | 10.80 | 8/8 |
| 1,025, fallback | 58.81 | 58.60 / 59.17 | 58.43 | 2/8 |

At 513, four plans allocated 5.89 MB versus 7.74 MB for the binary
controls and 9.47 MB for legacy. Both active cells also beat both
binary controls 8/8 under race. The fallback was near binary on
allocations and showed no win. Exact reports, ordered bundle IDs,
cohorts and member bytes matched in every row. One candidate pack
and one kept metadata pack: this shows a planner improvement for
this sparse/wide geometry, not a whole upload or WAN latency result.
[MA4732](../ma4732/README.md) is the separately qualified patch.
