# MA1297: a shared wire cursor preserves projected history gains

Same pinned engine with stock, direct specialized projection, and a
common history wire cursor. All 360 compare cells retained exact
plans and frame bytes on wide/deep/curl-name cohorts. All 824 persisted
rows also reified to exactly the values of the existing full decoder.

| Persisted all-selected-policy lane | Stock / specialized / shared B per plan | Median ms |
|---|---:|---:|
| Wide, 1,024 of 1,536 rows | 1,195,932 / 556,078 / 556,078 | 1.178 / 0.472 / 0.474 |
| Deep, 1,064 of 1,120 rows | 922,334 / 543,420 / 543,406 | 0.943 / 0.453 / 0.488 |
| Curl names, 1,014 of 1,270 rows | 1,029,116 / 552,110 / 552,112 | 0.850 / 0.410 / 0.421 |

The shared reader retains no-op memory (442 B wide and deep, 666 B
holdout) with small mixed timing changes versus specialized.
Extra full-reification timing used 30 cells on the same captured
stored rows: 14% fewer allocated bytes for each input and median
CPU-path wall within about ±6% of old (no CPU speedup claim).

Prefer one shared full/projected decoder over duplicating the schema
for each consumer. This confirms the engine-shaped experiment only;
a clean prune patch still needs exact apply/reopen and race/build
checks. Existing root-only fast extraction is outside the change.
