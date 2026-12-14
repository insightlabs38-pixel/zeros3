# MA2974 · Suffix inventory saves heap but loses scan and build time

Isolated native Go data structure, exact held keys plus deletion
bitmap and additions. Compared 20,000 and 112,000 digest
inventories at 0.1%, 2% and 20% one-update churn, seven paired
runs per condition and an A/A arm. All sets, memberships and
candidate counts matched the sharded-map oracle. Post-GC live
heap is not process RSS or a rotation rebuild peak.

At 112,000 entries, the compact heap was 0.51–0.57× stock
(7/7 in each lane), while ten repeated inventory scans were
1.56–1.87× stock and build+updates were 2.32–2.90×. At 20,000,
heap was 0.55–0.74× with scan 1.45–1.76×. Strong scan loss held
beyond the exact A/A control. Lower observed memory at higher
single-update churn reflects both arm capacities; do not use
it to replace LR830's eight-pass workload model.

Hold the suffix representation. [MA2975](../ma2975/PLAN.md)
tests keeping every byte in the vector to remove per-candidate
digest reconstruction. No DF92 policy or disk behavior changed.
