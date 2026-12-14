# MA3149 — corrected native partitioned placement-cache screen

Exact DF95/96 owner. MA3139's initial native lane omitted the real
partition and therefore did not establish anything about joint packing.
This replay explicitly builds the real partition and ordered retained
layout, asserts positive bytes, scales the same generated live graph
through a capped solve, and compares exact report and selected options.

Two exact arms each at weights 0 and 0.20, in ordinary and race groups
with current object bytes rechecked after reopen. Both arms make 838
full forecast scans in both policies. Selected layout remains 717,842
bytes at zero weight and 718,082 at 0.20. Preserve the synthetic
zero-crossing oracle but reject a scan-count claim for this real solver
shape. No default change. MA3159 separately distinguishes metadata-only
invalidation and within-option cancellation with an exact bitset.
