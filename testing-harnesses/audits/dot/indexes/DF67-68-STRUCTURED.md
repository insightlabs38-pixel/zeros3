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
