# DF77/78 current integration shortlist

Read-only engine base 6f3505b4ce112793e6ea6245bd2485b0f8933416; engine blob 4eda202b6796f965c3d532772ecff10648ae3a61. Earlier evidence: [MA1717 checkpoint](AUDIT-CHECKPOINT-DF7778-MA1717.md). Patches are stored under audit/dot, not merged into shared engine code.

- [MA1708](MA1708/): guarded history variant of the LIST/GC portfolio. Prefer it over unguarded block allocation for stores that can have little retained history.
- [MA1707](MA1707/): binary tier status and locality observer; exact reports, no layout change.
- [MA1722](MA1722/): combined tier and offload preview reuses one observation. Includes [MA1710](MA1710/). Use only its full patch or its exact incremental after MA1710. The LR563 pair saved 45–47% allocation with no remote operations.
- [MA1714](MA1714/): reject an entire reconstruction probe family when it cannot fit the remaining budget. [MA1718](MA1718/) prices the still-admitted probes with the same incumbent decisions but less isolated estimator work. These are independent patches.
- [LR562](LR562/) and [LR564](LR564/): the co-access estimator did not yield a general signed-read benefit. Native blocks reduced default local file bytes on two fixtures, but the ordering policy did not. No new default.
- [MA1721](MA1721/): possible immutable probe metadata reuse; hold for a real-release repeat and a proven offline scope.

Each independent engine patch changes the generated source stamp. When combining them, apply only the source changes and reseal once. Keep research/next, main and Duet unchanged.
