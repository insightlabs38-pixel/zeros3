# MA239 complete: one owner per canonical leaf fragment

**Selected for the exact DF46 audit overlay, not merged into the engine branch.** Build one immutable string per leaf for canonical keys and lowercase digest text. Slice it into typed rows, then use the existing JSON encoder. Original ordering, escaping, calculation of the payload limit, and serialization remain unchanged; portable descriptors are unchanged. No unsafe aliasing or file format changes.

Five arms: stock, digest-only arena, both, key-only arena and independent stock. Sealed leaves: 20 shapes spanning 0–513 rows, Unicode, escapes, shared/long and mixed lengths. Native closures: 175 generated plus 40 real Git-tree observations, with exact visits, proof and damaged-file diagnostics. Git fixture uses authentic paths and blob relations, not original file data. Both arenas consistently beat key-only on allocation count; digest-only can use slightly fewer cumulative bytes in synthetic cells.

| Cohort | Allocations stock → selected | Heap stock ratio | Paired wall | A/A wall |
|---|---:|---:|---:|---:|
| Git | 74,387 → 44,970 | .934 | .944 | .969 |
| Mixed holdout | 1,741,559 → 1,177,449 | .946 | .914 | 1.099 |
| Shifted holdout | 1,321,594 → 776,237 | .925 | 1.004 | .887 |
| Stable | 265,202 → 147,543 | .919 | .970 | — |

Retain this for allocation pressure, not a broadly established wall-time win. The native overlay passed 17 tests (one scale skip), 16 focused race tests, standalone build and file-level vet. The four controls and raw receipts are preserved.
