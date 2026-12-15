# MA3328: Native active-transaction prefilter evidence

The verified active-segment scan already sees record bodies.
Recording candidates there removed 449 separate four-byte reads
from a 451-entry / 82-unit fixture (433 reads / 66 units under
race), while keeping the complete original read and HMAC check
for every candidate. Ordered frames, tails and valid-prefix
positions were exact. Actual owner redo and shared-reader cuts
passed in normal and race.

Four paired ordinary combined scan-and-discovery samples had
medians 0.914/0.907 ms in two stock controls, versus 0.800 ms.
One paired stock repeat was faster. Candidate list allocation
was about 2 KiB extra in matched heap-pool states. This is not
a full-open result. [MA3339](../ma3339/PLAN.md) gates candidate
collection to actual transaction scans and explicitly verifies
reuse of ordinary, no-hint scans on DF103.

[Ordinary](raw/focus.log) · [Race](raw/race.log)
