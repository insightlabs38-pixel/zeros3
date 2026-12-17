# MA4990: streaming remote-collection due probe

After the grace passes a quiet store may repeat the due predicate with no
collect, and it currently reads and sorts the whole cold directory. The
predicate is existential. Compare sorted stock to a bounded names-only
scan; retain the first/recheck/time guards, all stub-magic reads and
failure-as-due semantics once a sidecar exists. Only the scheduler's
probe changes. The authoritative deletion path's strict probe, safe
ownership, grace, durable retirement markers and deletion remain untouched.
Ordinary/missing dirs, wide no-hit, real live stub+sidecar, orphan, retired
suffix and after-grace controls. Treat concurrent namespace walks as
advisory; no claim about exact probe order during external mutation.
