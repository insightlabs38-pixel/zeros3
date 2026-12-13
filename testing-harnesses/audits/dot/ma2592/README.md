# MA2592: keep recursive discovery caching in authority scheduling controls

MA2584/86/89 called the ordinary single-object primitive from a
test harness. The recursive path already shares endpoint
capability discovery. Prewarm that same stock session for all
endpoints in every arm and retest the two independent cohorts.
Compare exact data/version results and ingress bytes alongside
the measured timed section, not just independent-call timing.

The stock recursive path also commits keys in listing order.
These experiments preserve per-key history but do not establish
global commit order. Do not automatically adopt a concurrent
public scheduler from the direct-call results. A real transfer
design needs captured source version guards, independent per-key
commits, fallback, bounded preparation and order qualification.

All nine signed arms passed with prewarmed stock session discovery.
Cohort leaders imported 32,320 bytes across two requests, matching
serial; naive overlap used 64,640 bytes across four requests and
1–2 stale generations in all three rounds. Cohorts produced zero
stale generations. At 12 ms added per request, wall time was
0.283–0.290 s versus serial 0.827–1.036 s and naive 0.301–0.361 s.
This isolates duplicate authority transfers even after removing
discovery from the measurement. It still does not test a
lexically ordered production commit scheduler.
