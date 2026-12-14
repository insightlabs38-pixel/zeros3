# MA2895 — Reduce legacy path work without weakening refresh

One digest encoding and one path join produced the same path as
stock for all tested relative, absolute, normalized and trailing
separator roots. No retry or refresh logic changed. In a real
ext4 mixed DF91 store, 4,096 lookups per arm per pair measured
0.779× CPU and 0.783× prospective allocations on authority misses
(six/all seven wins respectively). Legacy hits reported 0.936×
CPU and 0.875× allocation. Grouped hit allocation was unchanged;
CPU differences in that unaffected path were mixed.

All 144 signed ranges matched on the three native lanes. No
signed performance claim: [MA2900](../ma2900/PLAN.md) measures
the complete same-binary signed path.
