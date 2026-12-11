# MA1546: hold the singleton owner-set representation

Compare inline first owner (spill on second distinct owner) to the
existing map, after the already-qualified MA1534 binary changes.
Singleton, empty, duplicate, and transition to the >64-owner shared
sentinel all generate the same cohort digests, with and without
cohort grouping. 32 native dry runs match every ordered plan and
usage field, with a real snapshot and active multipart in the
large 193 eligible-pack history case.

History allocations fell 1,663,744 → 1,620,688 B standalone and
1,687,744 → 1,644,664 B in the capped bundle lane (2.6%). Real curl
release lane saved under 0.1%, and wall timings were mixed.
**No default change.** The extra representation is not justified
by end-to-end planning gains in these fixtures.
