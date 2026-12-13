# MA2586: import one identical authority closure before bounded fan-out

Use the same MA2584 native repeated-source fixture. Compare
serial, four-worker naive overlap and an existing-protocol pilot:
perform one representative target's signed import first, then
replicate the other distinct keys with up to four callers and
fresh ordinary plans. Measure every import byte, not just the
success stats that omit rejected closures. Preserve exact reads
and one historical version at every destination. Separate
controlled stale-generation recovery from first-attempt success.

This applies only to known equal source bytes in this fixture.
It does not prove how to batch distinct versions/dependencies,
reuse export credentials, or skip independent destination
preconditions.

All 18 arms finished with exact bytes and version history.
At the 12 ms added request delay, leader-first took
0.392–0.459 s versus 1.103–1.417 s serial. It used the same
single 15,971 B import and no stale-generation failures.
Naive overlap used 63,884 import bytes plus one to three
stale conflicts; including controlled recovery it took
0.394–0.733 s. Advance to multiple independently identified
authority bodies, not broad adoption from one repeated-source
fixture.
