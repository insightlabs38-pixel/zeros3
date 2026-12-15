# MA3370: charge early proof misses as well as late misses

MA3369's per-plan circuit breaker reduced repeated late proof
work but left the all-early-expired arm probing each row.
Compare the incumbent, MA3369 late-miss policy, and a weighted
miss budget. Accumulate checked entries on failed attempts,
pause new proofs after 12, and resample after 16 rows.
A successful check resets the score. Keep full decoder and
all evidence for skipped or failed proofs.

Keep all-young, dispersed, and clustered time-order controls,
including early-old to young and late-old to young transitions.
This is a price/guard experiment, not a new criterion for what
may be pruned. No persistent state or format change.

Also exercise alternating early- and late-expiration at 50%
and dispersed late expiration at 75%. Consecutive-miss gates
must not hide poor behavior under interleaving.
