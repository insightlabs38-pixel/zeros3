# MA1395: release compressed inputs once a staging worker encodes them

Stock DF71/72 parallel repack, independent of any layout change. The staged row kept both raw input and its independently owned compressed payload. Once a compressed encoding succeeds no later writer operation consumes its raw input. Compare leaving the input field populated with not retaining it; all 24 actual reopens produced exact pack IDs in each pair, passed deep verification and returned exact sampled data.

| Fixture | Extra prepared input slice capacity in largest measured window, ordinary → candidate | Whole-repack wall/total allocation |
|---|---:|---|
| Compressible | 1.90 MB → 0 | approximately unchanged |
| Mixed | 819 KB → 0 | similar; no robust timing claim |
| Incompressible | 0 → 0 | unchanged mechanism |

The figure is directly observable retained slice capacity at a completed encoded window, not total RSS or allocator bytes. Raw payloads still retain the bytes they actually write, and carried payloads are unaffected. The next standalone patch simply removes the unused staged field and runs targeted compatibility, crash, race and build checks.
