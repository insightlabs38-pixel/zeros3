# MA695: simpler R+E split passes real scoped and complete optimizer liveness

12 matched exact cells, on identical DF55 inputs per family (loose baseline, R loose, R+E loose). All independently reproduced cache-disabled plans through normal scoped/full optimization, native history prune with store close/reopen and deep verification. Retained and final cache key sets matched byte for byte across all layouts; warm repeat wrote zero entries and never retired another existing member. No old packed key was replaced in any R+E case; the R-only case still observed E overwrites. Absolute names are stamped in a diagnostic test binary, so compare same-build digests, not identity with MA694.

| Family | Packed plus mutable loose file blocks, R only | Both R+E loose |
|---|---:|---:|
| Babel | 102,400 | 110,592 |
| Svelte | 212,992 | 258,048 |
| TypeBox | 864,256 | 1,425,408 |
| Vue core | 704,512 | 819,200 |

These seed receipts include the pack index but do not yet prove restart-safe mask publication or budget/GC handling. The R+E split is the lower-complexity **first durability candidate**, not a production integration: it avoids observed aggregate-key replacement for the analyzed flows. For TypeBox, the extra ~0.56 MB at seed may justify the more ambitious R-loose + durable E supersession after we test it. Four families cannot prove other kinds will never rewrite or that stale startup metadata cannot revive an old entry.
