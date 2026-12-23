# 182: Frozen protection cohorts and incremental parity update

Independent follow-through on unit176, exact DF143 owner/native pack-geometry trace. Unit176 found that formation of same-birth groups pays on correlated expiry, but regrouping survivors after mixed expiry can more than double data reads. Investigate a frozen geometry whose retired member ranges become explicitly represented zeros. A retired member's contribution can be reconstructed from exact verified departing data and removed from parity while leaving unrelated member placement unchanged. This requires a new authenticated group membership format, durable transactional update and recovery contract; none is built here. Every surviving member must retain the required recoverability, and parity cannot be treated as current if retirement is not committed.

The reference code reads the actual native varied-shape inventory and verifies its reimplemented existing geometry costs exactly against unit176's native per-pack and birth-group totals. It compares full birth regrouping with frozen group geometry; when a member disappears charges departing data, conservative partial boundary data, existing touched parity bytes, affected slice writes and complete metadata refresh. It also separately prices replacing the whole parity file on every such change, because current durable per-file publication does not offer a proven incremental atomic parity update.

Ratios versus original independent per-pack protection, based on that exact 36-epoch native trace:

| Real corpus / expiry | Frozen parity byte-epochs | Frozen modeled reads | Frozen slice writes | Whole-file write comparator |
|---|---:|---:|---:|---:|
| CLDR birth |0.494|1.000|0.494|0.494|
| CLDR mixed |0.656|1.889|1.061|1.483|
| CLDR long |0.501|1.081|0.548|0.742|
| ELF birth |0.417|1.000|0.430|0.430|
| ELF mixed |0.548|1.857|0.965|1.242|
| ELF long |0.416|1.050|0.464|0.629|

For mixed expiry, frozen slices moderate full birth regroup read cost 2.37x→1.86–1.89x, write cost 1.22–1.35x→0.97–1.06x, while holding parity space longer. Whole-file replacement may erase write benefits in mixed case. In long-lived groups with one short member, frozen geometry approaches 1.05–1.08x independent read cost rather than 1.48x birth regroup. Formation at birth remains Pareto attractive when group members expire together.

A separate deterministic algebra experiment uses actual CLDR and ELF corpus bytes, shaped by actual captured pack sizes, with the exact DF141 two-parity field/generator coefficients and the same conservative placement geometry. Full re-encoding equals incremental parity byte for byte after every one of 30 member retirements; representative reconstruction of first/last missing data columns agrees exactly, including zeroed ranges and live bytes. 66 checks including initial groups. This is local reference algebra on source bytes, not encoded native packs, native repair, crash consistency or failure-domain qualification. The true format must include membership/digest metadata, a safe deletion transaction retaining departing bytes until recovery can rely on the new parity, and full verification of any recovered member. No production protection guarantee is relaxed.

Held promising rather than accepted: prototype dual-version parity slice log or immutable changed-slice records, compare committed membership and recovery with every cut, and price metadata allocation, read amplification and repair scope. The native budget for repair/encode and actual storage geometry will decide whether the improvement survives. Code and model outputs retained; use unit176 holdout-panel.txt as input. No cumulative work.
