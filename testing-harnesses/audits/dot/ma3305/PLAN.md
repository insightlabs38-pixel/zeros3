# MA3305: Capture pack state under the epoch locks, enumerate after

Beyond multipart copies, maintBegin walks every sealed pack,
constructs a roster and hashes its identity while holding Store.mu
and commitMu. The existing immutable packState can be captured
under the same locks as the journal and namespace. Publish the
pin epoch before either lock opens, then enumerate only that
captured state's sealed pack identities before returning to the
single maintenance caller. Other observed readers of the epoch
only access pin/live fields, not its pack roster or idle totals.

Use a deterministic cut just before roster enumeration. Verify a
signed PUT can complete while the candidate is held there, but
not in stock; the new actual pack must not be in the captured
roster, its manifest must be pinned, and the new journal root must
reconcile. Preserve old pack count/hash/membership and exact signed
readback. For a larger synthetic inventory quantify roster work
under the locks separately from elapsed maintenance time.
