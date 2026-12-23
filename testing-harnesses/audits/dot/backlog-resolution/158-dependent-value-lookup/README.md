# 158: Scalar native location lookup after checked row scratch reuse

D63-A dependent experiment on **only** independent accepted unit 151 (engine 4ee4df60b7509aeb8e19b182936b2bdda46716bf, patch e71cdfca). Previous 146 on the owner without row scratch was held; 151 removed the remaining private row-buffer allocation, allowing this separate experiment to test a location-value return without allocating a separate pointer result. Same exact native liveness and rebound sorted rows, original `best` pointer API remains independent oracle. No cumulative integration.

Same-bin six rotated paired 160,000-query loops per lane on actual native overlapping persisted runs, including positive/mixed/negative, retirement, derived fallback, resident and same-run rebound controls. Every lookup matched exact original pointer location and aggregate. Results:

| Lane | Old median ns/op | Candidate | Old B/op | Candidate B/op |
|---|---:|---:|---:|---:|
| all-positive | 539 | 490 | 81.46 | 0 |
| mixed | 646 | 505 | 40.73 | 0 |
| negative | 152.5 | 143.5 | 0 | 0 |
| retired-hot | 686.5 | 534 | 34.91 | 0 |
| derived-fallback | 573.5 | 740 | 34.91 | 0 |
| resident-positive | 211.5 | 229.5 | 0 | 0 |
| resident-mixed | 164 | 198.5 | 0 | 0 |
| same-run-rebound | 286 | 252 | 46.55 | 0 |
| same-run-retired | 311 | 299 | 46.55 | 0 |

Positive allocation completely eliminated in the paired model, material median improvement in mixed/retired paths, but derived fallback +29% and resident mixed +21%, with noisy measurements. No general default. Candidate's resident dispatch moved from original simple inlinable shape to larger lookup function; separating fast value path from the resident/fallback path might improve the result. Test with native mixed publication and actual concurrent readers before accepting. Do not use a fallback shortcut that skips verified row checks.

Patch is **experimental only**, pinned to exact 151 engine rather than owner or cumulative source. The unqualified experimental source blob c55e7ddec3d2d6d70af5a44db0023cf0d8b92c82 preserves the owner/151 producer stamp because candidate was not accepted; any future accepted change must regenerate it. Reproduce using Go 1.27, exact independent base 151 and patch, code, and TestBacklogLookup146. Ordinary focused test all nine lanes passed; no full gate or additional race claim.
