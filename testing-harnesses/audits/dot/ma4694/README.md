# MA4694 complete: clean fork-descriptor patch, wider timing still held

Standalone DF121/122 patch against `fe1f3f017942d4dcfe8c014a63dd1c8ed72c7b94`.
Reuse the authenticated compact manifest for fork decisions; expand
chunk references only if the existing destination decision can write.
Restore, budget, publication, hashing, and retry behavior are unchanged.

All 23 selected groups passed normally and under race, including the
signed DF121 lifecycle, lost replies and snapshot controls. Both Linux
builds and exact inverse comparisons passed. A test-only alias of the
pristine method independently matched the clean method's exact outcome.
Ordinary unchanged 12 MiB checks allocated 7.342→0.206 MB per 250;
fresh-large remained 7.328 MB with no demonstrated timing acceleration.
[MA4696](../ma4696/PLAN.md) tests full signed timing; no default claim.
