# MA1358: require persistent descriptor churn, not just a scattered prefix

A holdout puts 72 different packs at the front then groups the
rest of the page by pack. The original one-window heuristic
grouped unnecessarily: median 1.08 → 1.18 ms despite fewer opens.
Requiring both a front and middle window to exceed the descriptor
capacity skipped this false trigger and left allocation and opens
exactly unchanged; wall remained mixed (1.18 ms median, 2/7 wins).
Do not claim the precheck is free in every case.

The two-window guard still grouped the genuinely saturated
fixture in every candidate repeat: 2.73 → 1.24 ms, 1,000 → 72
opens, seven of seven timing wins. Clustered and default-cache
fixtures did not group. All ordered timestamp vectors were exact.
Only consider this narrowly scoped optimization, after independent
signed and live maintenance proof. No default has changed.
