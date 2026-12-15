# MA3395: cold recovery check after the DF104/105 owner advanced

From immutable audit commit `4399559fdbdca301173d1c46c79320667946486e`,
an empty directory fetched three checked bootstrap files, recovered
548 runtime files, then reverified all 548 without network writes.
The native launcher status recognized completed stages and queued
only unfinished ones. No Go test or benchmark was rerun in this
checkpoint check. This pin predates the MA3381 and MA3389 final
receipts; their earlier status in the log is intentional.

To reproduce using `run.sh`, REF is the exact pinned audit commit
and AUDIT_ROOT points to the three already-attested bootstrap
files at the same pin. The target argument must be an empty
directory. Use a latest exact pin for recovering ongoing work
rather than this historical validation sample.
