# Structured serving coverage, DF65/66 to DF67/68

Historical tested commit 097a411a83bf7e7a323ddc16d3c9f05e929b0b40, engine blob ad201b7b62de76304dc5e85d80a3d9c9cb400a08. Verified forward target 12935983542a73d42cc53c696f36db25150b46e1, engine blob 69fe59f69f83f946e624d04e9aa0627115785280. Read-only refs checked for main, research/next and Duet; only audit/dot published.

| Scope at historical pin | Finding | Verdict and handoff |
|---|---|---|
| `repReadCache.putRep` around 67724 | [MA1117](../MA1117/RESULT.md) | EFFECTIVE for residency in the exact 2 MiB gate; wrapper-only incremental for MA1116. |
| SST range path around 131448, 132596 and 139025 | [MA1120](../MA1120/RESULT.md) | EFFECTIVE for exact compact capacity at 4 MiB; separate add-on after MA1112. |
| Shared wrapper and typed plans | [MA1118](../MA1118/RESULT.md), [MA1125](../MA1125/RESULT.md) | PROMISING; measured mixed CPU and allocation separate from clean patch qualification. No blanket policy change. |
| Parquet replay dispatcher, around 134528 | [MA1121](../MA1121/RESULT.md) | NEGATIVE_WITH_EVIDENCE, preserve but do not adopt. |
| Parquet schema transient state | [MA1122](../MA1122/RESULT.md), [LR420](../LR420/RESULT.md) | PROMISING for allocation only, pending simpler clean scope and independent producer holdout. |
| Physical root pricing around forward 68300 | [LR422](../LR422/PLAN.md), [MA1127](../MA1127/receipt_test.go), [MA1128](../MA1128/PLAN.md) | ACTIVE, no measurements claimed here. |

Reuse only the [established MA1106 portfolio](../MA1106/RESULT.md) or the independently ordered optional branches. The [clean mixed stack](../MA1125/RESULT.md) is based on MA1117; do not stack it onto MA1106, MA1112 or MA1120.

## Qualified alternatives and diagnostics, Dec 10 continuation

| Question | Reusable result, not production integration |
|---|---|
| Tight manifest root pricing and FIFO | [MA1130](../MA1130/RESULT.md) standalone price, [MA1131](../MA1131/RESULT.md) live FIFO, or [MA1132](../MA1132/RESULT.md) combined with Linux builds [MA1133](../MA1133/RESULT.md). |
| Packed sparse descriptor offsets | [MA1136](../MA1136/RESULT.md) broad standalone and [MA1137](../MA1137/RESULT.md) alternative including price+FIFO both re-key **disposable** C/O/P plan caches, verified 18 miss→18 hit with identical graphs. They are not stacks. |
| Same producer identities | [MA1140](../MA1140/RESULT.md) post-open serving-only all-stored manifest Concat; preferred over [MA1138](../MA1138/RESULT.md). Wide table 5,128→160 bytes; [MA1141](../MA1141/RESULT.md) measured zero extra opens or extra verified-source bytes, quiet on refused admissions. Do not assume composition with MA1132 or whole throughput. |
| First-use root read allocation | [MA1143](../MA1143/RESULT.md) exact signed packed evidence, qualified diagnostic; clean [MA1145](../MA1145/PLAN.md) pending. [MA1144](../MA1144/RESULT.md) width/fused parser screen pending [MA1146](../MA1146/PLAN.md). |
| Joint metadata/decoded tuning | [LR426](../LR426/RESULT.md) mixed win, [LR428](../LR428/RESULT.md) 4 MiB idle-reserve loss. At 8 MiB the 1 MiB share kept metadata hits on both traces. No default! [LR429](../LR429/PLAN.md) and [LR430](../LR430/PLAN.md) are native follow-ups. |
| Held alternatives | [LR425](../LR425/RESULT.md) equal-byte bins exceed scan cap on a holdout; [LR427](../LR427/RESULT.md) global digest dictionary loses and within-root IDs are unique in this sample. |

**Latest serving portfolio:** [MA1147](../MA1147/RESULT.md) independently qualifies MA1132 + MA1140 + [MA1145](../MA1145/RESULT.md) without producer cache re-key. Use the single combined patch if that exact scope is needed, not a stack. [MA1146](../MA1146/RESULT.md) excluded the fused parser after native signed controls. [LR431](../LR431/RESULT.md) confirms an admission cliff, not a universal smaller cap; [MA1148](../MA1148/PLAN.md) probes compact SST trailer storage.
