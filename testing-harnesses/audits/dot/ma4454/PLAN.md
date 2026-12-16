# MA4454: determine whether retained late-span pack bytes can be recovered
Start from the same verified signed ingestion/late-update and prune/GC
fixtures as MA4450. Apply a conservative half-live repack policy, then
a wider partially-live pass, reporting their costs separately. Reopen,
verify actual signed current files and deep pack contents after each.
Measure exact physical allocation on the native scratch filesystem,
not object-tier charges. No change to migration cadence or defaults.
