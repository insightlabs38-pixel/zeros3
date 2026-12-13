# MA2563: don't start an extra goroutine for one remote GET

The cached fill path already waits for all jobs before returning,
even when running as its own background prefetch goroutine. Many
small misses own one contiguous range, so use the caller directly
in that case. Keep simultaneous workers for split runs, incremental
publication and every existing error/report/waiter path. Disk hits
that own no GET remain a no-network path. Nothing changes cache
sizes, fan-out limits, retries, or fill epoch ownership.

Compare stock/pair control/candidate over actual signed remote pack
ranges with either one or two runs. Verify every byte, actual GET
count/bytes, native corruption-detection regressions and race checks.
Any reported timing applies to the measured test lane, not real
network latency nor the full Verify path.

All 18 signed benchmark arms returned exact bytes. Single-run arms
each made 24 GETs for 1,179,648 B; split arms each made 48 for
786,432 B. Single-run allocation medians were 4.665/4.678→4.653 MB
and median local time 12.4/12.1→11.4 ms. Split runs stayed between
stock timing/allocation controls. The saved goroutine did not
translate into a material allocation win under this native load.
Retain the prototype, not a default or a merge recommendation.

All four focus groups and the two targeted race groups passed.
Native qualification is on the DF86/87 close + MA2556, not on the
changed DF88 fill-lifetime implementation. Do not port an
insignificant method win over the new lifetime fence.
