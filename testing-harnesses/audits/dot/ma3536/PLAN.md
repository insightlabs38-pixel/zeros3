# Clean bounded automatic expiry candidate (16 aborts per turn)
Only maintenance expiry uses the new grouping of existing abort
frames. Keep serial mutation order, revalidate each upload, release
only Store.mu while the journal is durable and apply after confirmed
append. Preserve existing cap, UTC scope, interactive abort and
frame format. Cancellation remains explicit between groups; an
in-flight durable group can finish up to 16 aborts, not up to 128.

Require exact DF104/105 signed remaining upload roster after
restart (128/147 expired with eight append barriers), v1/J2
cancel-after-commit progress, the owner's rollback/expiry scope
witness and both Linux builds. MA3530 foreground measurements and
MA3533 actual process cuts are separate prerequisites. This stays
a branch alternative, not a claimed universally better default.
