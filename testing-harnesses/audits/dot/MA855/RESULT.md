# MA855: Git representation space can reverse after real history expiry
Fresh CDC and ordinary-policy stores started from the same two cohorts as [MA853](../MA853/RESULT.md). Visible deletion alone kept the older OFS roots. Native history prune retired exactly four engineered and three natural OFS versions in each arm; then GC/repack/compact/reopen and deep verification passed. Remaining REF bytes and sampled ranges matched their original packs.

| After actual OFS history expiry | CDC allocated file bytes | Retained native Git | Change vs CDC |
|---|---:|---:|---:|
| Git/Libarchive, both hash widths remain | 1,515,520 | 1,318,912 | **−13.0%** |
| Natural jq/nginx/curl, single form remains | 5,402,624 | 6,172,672 | **+14.3%** |

In these isolated test stores, exact native authority-to-CDC revert removed all surviving representation authority records and after another reclaim settled at 1,519,616 and 5,398,528 file bytes (both within one 4 KiB block of their CDC controls). Exact bytes and Deep Verify passed after reopen in every lane. Do not automatically revert a live store; this is an observed cohort-retention effect, not a change to policy. [Receipts](raw/storage.log).
