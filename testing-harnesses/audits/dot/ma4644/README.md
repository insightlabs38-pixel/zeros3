# MA4644: registry capacity, validation and insertion in one stamp

Assembled directly from the pinned DF119/120 engine without stacking
compiled producer stamps:

- MA4594 refuses a next registry larger than the existing reader
  limit before persisting intent.
- MA4618 replaces the validation membership map with a monotonic scan
  of the two already ordered rosters.
- MA4624 builds the inserted backup-root slice once, with no change
  to predecessor ownership or release operations.

All 13 affected groups passed normally and under race. They include
signed backup and restore, overlap release and takeover interruption,
protected-set validation, and capacity refusal before intent. Both
Linux builds, one producer stamp and exact forward/inverse passed.
Allocation measurements are those of the independent component
experiments, not a claimed combined wall-time result. Release-event
retention, typed JSON sealing, root binary reserve and proof writers
are deliberately separate. Use this patch rather than stacking the
three constituent producers.
