# MA2922 · Native grouped descriptor inventory stopped at Store.Close

The ext4 inventory fixture wrote 1,024 real small objects with
a deliberately tiny native group target. Its first writer-close
assertion failed: grouped files still had live descriptors.
No multiple-reader scaling or serving result is claimed from this
run. Limits were only read, not changed, and the check never
attempted to exhaust its process budget.

The DF91 Close path releases journal, pack and other resources
but does not call the authority index teardown used by explicit
authority revert. [MA2925](../ma2925/PLAN.md) measures exactly
retained handles with retained Store references and proves scoped
cleanup cannot allow a stale index to reopen. Preserve this
failed first invariant in `raw/close-observation.txt`.
