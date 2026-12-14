# MA3097 · Reject impossible publication units before any write

A wide retained-history benchmark exceeded the segment envelope.
The unit bridge currently treats most commit errors as ambiguous,
even when the record could have been rejected before touching the
segment. Check the exact envelope size before encoding or submitting
the unit, and report the existing definite-not-written class for
that preflight rejection. Do not split an accepted submission, retry
an uncertain write, relax any integrity check or change format.

Use an isolated defensive boundary test of the patched internal
encoder preflight (no unpatched network exercise), then confirm an
ordinary transaction, authenticated frame replay and store reopen
still work afterwards. Cover existing durability, failure, panic,
race, exact patch and both Linux builds.
