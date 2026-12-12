# MA2404: qualify partition-local solver snapshots with the bulk-copy control

MA2401 measured exact plan equality and 24× fewer rollback slots across 24 independent histories, but ordinary gathering slowed the one-full-partition synthetic control. This standalone candidate retains bulk cloning for contiguous ordinal spans, so the all-node route does not gather. Noncontiguous phases still copy only the selected partition; no global evaluator state is removed, scoped restores still use the same graph choices, and the release-gap search reuses its already captured immutable starting snapshot. Verify copied values and nonaliasing directly, compare the two real-history stock record fingerprints, and run known multi-base, signed range and optimizer outcome paths before recommending. Leave the separate possible removal of unused checkpoints out of this patch.


## Qualification checkpoint

The first two exact-history and layout checks passed, but the broader existing multi-base optimizer check exercised a rollback in the minimum-gain branch that still used graph-wide ordinals on the local vector. No standalone patch was published. The generator now routes that branch through the same partition-local restore function and checks that no old indexed access remains in the solver. Qualification reran on the newly generated source, including the multi-base and release-after-collection tests. Earlier passes are not treated as receipts for the corrected source.


## Result

Corrected producer-stamped source `c456ea1f45f4baef18a73c7d6020caee0f16deff` on integrated DF84/85. Exact patch reapplication, seven focused checks, three race checks and both CGO-free Linux builds passed. The broadened multi-base rollback, release-after-collection, signed compiled representation and exact optimizer outcomes all passed. Both real-history stock record fingerprints remain exact, and contiguous, full and noncontiguous snapshot layouts return non-aliasing copies.

MA2401's snapshot counts describe copying, not total process allocation or CPU. The patch retains the original bulk clone for whole-graph contiguous parts. It does not include MA2403's partition member slab or the unused-snapshot idea tested separately in MA2405.
