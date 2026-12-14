# MA3045 · Make the concurrent loose inventory test start on actual writes

The loaded DF94 run saw zero reclaims before the concurrent goroutines
were required to have published even one orphan. Gate the first pass
on one successful loose CAS publication per writer, then let writers
continue during all scheduled passes. Preserve the existing oracle,
reclaim and final exact-audit assertions. Join writers on early test
failure as well as success. Compare existing and new test at identical
DF94 production bytes on pinned modest and contended CPU schedules,
record exact failure categories, and run the new test under race.
Not a production defect claim or a change to maintenance.
