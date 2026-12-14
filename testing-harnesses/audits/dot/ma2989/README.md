# MA2989 · Preferred integrated portfolio with compact DF93 queries

Read-only DF92/93 owner `619728c8156c3cf814211c0eee9e356c83e35194`.
This one-stamp patch extends MA2973's audit and stats-walk fix
with MA2986's compact root ordinals. Do not stack the individual
source-stamped patches. No format or wire change. The held
canonical discovery, compact inventory, tagged-hit and two-pass
experiments are not included.

Fourteen focused intersection groups passed normally and under
race. Coverage includes the pinned independent signed membership
and damaged-manifest oracle, concurrent queries, exact stats
continuation, integration inventory, concurrent stats/verify and
both abrupt legacy-regroup restarts (96 signed ranges per phase).
The patch reapplied exactly, producer closures are unchanged
and Linux amd64/arm64 built. The prior MA2968 and MA2973 proofs
cover the constituent portfolio, not a new full root-suite run.

[Scale evidence](../ma2987/README.md): a signed 3 MiB queried object
in the 20,000-object, eight-snapshot fixture allocated
74.19→17.86 MB, with 0.524× paired CPU and exact response.
Without snapshots the allocation savings are smaller and
timings did not promise a reliable win.
