# LR683: plan tiny-seal coalescing against real allocation units

In a scratch journal of 32 heterogeneous explicit tiny seals,
choose contiguous groups of at most four. Keep three selected
cursor boundaries. Compare uniform pairs with dynamic programming
that prices both rounded file sizes and the rounded descriptor.
No recompression. Native deep verify, the entire logical journal,
surviving objects, and all protected cursor fields remain exact.

| Candidate | Segment files | Serialized history B | Real allocated history B |
|---|---:|---:|---:|
| Stock | 32 | 82,823 | 155,648 |
| Pair-copy | 16 | 80,135 | 118,784 |
| Exact allocation plan | 18 | 80,471 | 102,400 |

Predicted allocation matched ext4 for both plans, including the
descriptor. More files and slightly more serialized bytes still
beat pair-copy by 16 KiB because file blocks rounded differently.
But prior-cursor median wall ratios were 1.028–1.197 against stock
with the exact plan, versus .967–1.050 with pairs. Preserving
selected start boundaries is not a guarantee of unchanged read
cost. Keep both offline options; do not promote a space-only
planner or rewrite normal-floor seals.
