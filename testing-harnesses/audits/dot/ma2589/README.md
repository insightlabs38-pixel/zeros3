# MA2589: hold out two unrelated authority bodies

MA2586 imported one local native body before making duplicate
destination-key requests. Test two independent migrated source
families, each with its own known authority base and six target
keys. Compare existing serial, naive four-wide, and up to two
independent cohort leaders, then four-wide followers. Keep source
and destination bytes and one version update exact. Count all
imports on the server, not success counters. A failed conflict
retry is only permitted on the owned fixture with verified
unchanged base. These experiments alone do not justify any
general destination schedule or changes to production wire.

All nine arms returned exact bytes and one new version per key.
With 12 ms request delay, serial took 1.12–1.49 s; cohort
leaders took 0.387–0.462 s with exactly two imports (32,320 B)
and zero stale generations. Naive overlap including conditional
repair took 0.307–0.483 s but sent exactly four imports
(64,640 B) and saw up to two stale-generation conflicts.
Cohort scheduling saved wire and avoided retries, not reliably
wall time versus naive overlap. This holdout has genuinely
different bases. A shared transitive authority dependency needs
its own control before any production batching proposal.
