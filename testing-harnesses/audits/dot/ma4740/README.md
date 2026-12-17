# MA4740 complete: deferred cohort work held after a modest dry-run win

Exact DF121/122. Stock cohorts format every root immediately. The
lazy arm formats only after the first qualifying cold insertion.
In online arrival grouping (which clears cohort IDs), the skip arm
omits the observer. Offline it retains the lazy arm. All reports and
ordered member IDs, cohort labels and sizes were identical, normal/race.

At 1,025 manifests and one candidate pack, four online dry-runs
allocated 16.60 MB stock, 16.47 MB lazy, 15.21 MB skip. Medians
60.7/59.3 ms controls vs 54.4 ms skip; skip beat both 5/8 ordinary
and 5/8 race. The one-manifest online arm had no reliable latency win.
The fixture's candidate was large enough to be offloaded immediately;
this did not test a nonzero held-group deadline or shared authoritative
base graphs. Skipping the observer changes root ordering and refolding
even though it cannot change online cohort IDs. Keep test-only until
added liveness/authority checks and a meaningful post-MA4732 workload.
