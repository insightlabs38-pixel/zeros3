# MA2225: Direct manifest lookup against persisted locators

Repeat MA2220 with actually persisted locator runs and no resident levels (two runs for inline, four for files). All 36 dry reports, exact metadata pack sets, and ordered cohorts match. Inline keeps the same one metadata pack and offloads seven, external-file manifests keep zero metadata packs and offload 48.

| Fixtures | Paired allocation | Paired wall | Wall wins |
|---|---:|---:|---:|
| Inline | 0.521× | 0.668× | 9/9 |
| Manifest files | 0.374× | 0.546× | 8/9 |

This is the dry planning path on small fixtures, not upload speed. Compare resident results in MA2220 (marginal). Qualify only a conservative disk-run and sparse-manifest guard; use the original scan for resident, dense, or graph-backed views.
