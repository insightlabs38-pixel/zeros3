# MA3226: Post-durability expiry acknowledgment cuts

Matching a pre-sync rollback is not enough: a J2 group can already be
durable when updating the acknowledgment watermark fails. Reuse the
owner fault seams for failed advance and failed advance plus removal.
Prove exact admitted first-group membership before/after owner reopen
and that a poisoned writer cannot start the later group. Explicitly
distinguish reported count from replayed durable count. No change to
the journal or published wrapper.
