# MA2871 — Compact two-reader staging restores most of the allocation cost

Against the sealed fence on the same native data, the ordinary
two-reader arm was 0.672× wall / 1.035× CPU / 1.178× allocation.
Pre-sizing the frozen identity cache at the exact unique count gave
0.654× / 0.949× / 1.111×. Compact staged probe records plus pre-sizing
gave 0.644× / 0.941× / 1.020×. Wall improved in each of seven pairs
for every overlap arm; compact CPU improved in five of seven.

All 168 signed ranges, physical pack bytes, and deep verification
matched. No worker policy selected: this is warmed filesystem on the
small-record dense fixture, and parallel CPU budgets differ across
machines. [MA2873](../ma2873/PLAN.md) uses the genuinely persisted
million-row workload and one/two processor controls.
