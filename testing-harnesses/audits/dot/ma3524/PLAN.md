# Clean no-index wide multipart delete: preserve commit order
Only let Store.mu go during a read-only scan at 32,768 or more
in-flight uploads. Keep commitMu for the entire operation and
reacquire the namespace mutex before returning an error or
appending the durable delete. Small scans remain unchanged.

All live membership writes (create, abort and completion) take
both locks. Checkpoint hydration and shared journal replay replace
or populate maps before the Store becomes available. The bucket
field of a published upload is immutable; part mutations do not
change that membership. This lock invariant is documented at
the field. Don't stack the optional MA3516 index.

Compare threshold edges, signed local refusal and negative
success, actual racing create/delete with only valid outcomes,
then reopen and verify independent foreign upload persistence.
MA3522 supports the 32,768 guard; the 16,384 cohort did not.
