# MA3084 · Qualified one signal per root-commit submission

Stand-alone `sealed-df94-root-submission-completion.patch` against
DF94-close `2cb714ae5c9124f409be5d433bbe2ff805f057f5`. Candidate
Git blob `c7a5cc03688f3703f4aa6b1bc2358ba1c9c23c91`. Do not stack stamped patches. No XML, request
roster, format, queue split boundary, durability or ordering change.

Only the first member owns a completion signal. The leader resolves
all members before closing a signal, and the existing group cut
never splits a submission. Normal and race qualification passed 11
groups each, including a queued group behind an actual blocked journal
sync, mixed errors and exact reopened history, journal failure and
leader panic, transaction group cuts, signed DELETE and producer
identity. Both Linux builds and exact reapplication passed.

MA3081 saved 999 allocations in the 1,000-key lane. Existing-object
timing was noisy, so MA3086 tests durable performance separately.
This change is not part of the namespace-only MA3087 composition.
