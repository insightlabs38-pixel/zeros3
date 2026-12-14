# MA2968 · Qualified DF92/93 port of the audit portfolio

Read-only owner: `619728c8156c3cf814211c0eee9e356c83e35194`.
The port replays 45 source hunks without fuzz, regenerates both
generated regions, and preserves DF93's successful authority
listing in the overlapping reachability constructor. The active
roster used by stats is the same successful listing, including
the wide sorted routing arm. No on-disk or wire change.

29 focused test groups passed both normally and under race.
This includes the original 464 byte-exact signed comparisons
per phase, process-kill regroup cuts, real pin/delta/representation
checks, plus DF92/93 inventory, stats, query and snapshot oracles.
The combined integration oracle passed again in retire-all mode.
The independently reapplied patch matches the stamped source;
producer closures are unchanged and Linux amd64/arm64 build.

Use `sealed-df9293-audit-portfolio-with-regroup.patch` for the
integrated owner, not the DF91 patch. MA2964's measured
allocation result belongs to the old matched benchmark; no
new throughput or memory-performance claim is made by this port.
