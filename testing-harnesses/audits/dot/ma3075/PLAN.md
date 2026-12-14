# MA3075 · Clean DF94 LIST pinned capture

Qualify the narrow MA3069 and MA3072 candidate without benchmark toggles:
capture the generation reference and immutable overlay blocks under Store.mu,
then begin the existing LIST iterator after unlock. Other callers still
construct their iterators in the same caller-held lock; the capture helper
is shared only to avoid duplicating reference lifecycle code. No earlier
error checks, page validation, wire or cache policy change.

Test a real pinned capture across mutation and generation swap, and hold
the first real page-cache shard to prove an actual LIST has already
released Store.mu. Run existing signed pagination/error and namespace
generation tests normal/race, check producer identity, and build both
Linux targets. Report MA3072 method/tail evidence separately.
