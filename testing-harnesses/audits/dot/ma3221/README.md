# MA3221: Grouped append for bounded multipart expiry

Test-only alternate expiry uses at most 16 of the same abort frames
per append, without holding the reader mutex through durability.
Every candidate is rechecked under the ordered mutation lock. Rule,
prefix, initiation cutoff, 128-item pass cap and journal formats
are unchanged.

128 records required 128 → 8 journal sync calls. J1 wrote the
same 9,728 journal bytes; grouped J2 wrote 26,112 → 10,752 by
avoiding group envelope repetition. Both lanes reopened with eight
older candidates and the exact young same-key and other-prefix
survivors. Both formats passed short ENOSPC write/rollback with
no visibility advance, unchanged remaining sessions after reopen,
then a retry that skipped the already-aborted candidate.

These are API barrier counts and logical journal bytes, not physical
disk timings or a claim of atomic legacy crash replay. Pre-cancel
is unchanged; acknowledgment can still finish an in-flight group.
Native foreground timing and in-flight cancellation are MA3225.
Keep experimental until those tradeoffs are measured.
