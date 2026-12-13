# MA2591: cohort leaders with a common authority dependency

MA2589 held out unrelated bases. Now build two source stores with
different edited roots that both require exactly the same native
base SHA. Pre-import that base once on the destination. Compare
serial, naive overlap and one leader per exact body followed by
bounded followers. Reconfirm actual native fixture topology;
without the shared base, this is not a qualifying holdout.
Use exact target bytes/history and actual ingress request/byte
counts. No transitive reuse, production scheduler or default
change is implied unless the measured case justifies follow-up.

Nine native arms passed against the official integration engine.
The two independently migrated roots both reference the same
verified base SHA, preimported exactly once. Serial and cohort
arms each imported 5,679 bytes across two requests. Naive
overlap imported 11,358 bytes across four requests and produced
0/2/1 stale generations; cohorts had none. Cohorts took
0.386–0.390 s versus 1.125–1.376 s serial and 0.401–0.481 s naive
under the 12 ms per-request delay. Exact bodies, histories, and
unchanged old target after any failed naive attempt were checked.
This uses per-object entry points (not production lexical-order
recursive replication); it does not establish a safe scheduler.
