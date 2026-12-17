# MA4700: guarded current-epoch wide reply storage

A staged audit-only candidate for DF121/122: keep the exact existing
canonical JSON bytes after encoding a wide reply; keep narrow replies
typed. The same byte slice serves the initial response and a retry.
No change to admission, run lifetime, sequencing, committed results
or restart behavior. The threshold is an experimental width, not a
recommended default. Validate exact signed success/error bytes,
replayed state, existing DF121 retries and both Linux builds.

A width-only guard may retain more when the namespace already owns the
version strings. [MA4704](../ma4704/PLAN.md) prices that case; even if this
candidate passes signed replay it is not a default recommendation.

The first signed attempt caught a replay-only mismatch at the 32-row
boundary. The candidate had stored a pointer to the result interface;
the retry missed the raw-wire branch. Store the interface value
itself, and require unchanged signed success/error bytes at 1, 31,
32 and 128 rows before any qualification. This was an experimental
candidate failure, not a stock engine finding.
