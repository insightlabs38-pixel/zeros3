# MA3986: memory-first sorted spool capacity and after-spill residency
New DF110/111 owner only. The nominal cap uses live lengths; actual
retained capacities can exceed it, and the first disk run can leave
its oversized memory-first index attached to later small runs.
Compare stock, conservative capacity-controlled growth, index trim
after the first spill, and both. Native small/large/index-heavy/mixed
spools, stable ordering with ties against an independent reference,
actual temp-file lengths and allocation/time, normal/race and the
existing exact managed-component spill check. Measure tradeoff of
earlier spills; do not assume reduced copies or a new default.
