# MA3506: qualified wide-only bucket roster unlock
The copied bucket roster is complete under the existing mutex.
Use the unchanged comparison sort outside it only at 2,048 or
more entries; the small path retains the incumbent order and lock
scope. No counters, caching, persistent change or XML rebuild.

Four ordinary and three runtime-race groups, both Linux builds
and an exact forward/inverse. Real signed listings immediately
below and at the guard matched two exact snapshots. Twenty-four
additional signed reads per lane during durable same-name
deletion/recreation never mixed snapshots. Durable reopen after
dropping below the guard preserved every byte. Existing ordinary
and VHost bucket-list controls and producer identity passed.

Read MA3494 and MA3500 for signed fixed-work fairness results.
Choose this separately from direct XML pending their MA3508
composition comparison; do not infer additive latency gains.
