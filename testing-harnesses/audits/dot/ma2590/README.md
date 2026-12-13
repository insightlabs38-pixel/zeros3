# MA2590: combine the four directory reliability and lifetime guards

Combine the independent MA2581 source-handle correction, MA2585
completed-plan release, MA2587 conditional scan-size guard and
MA2588 prospective charge. Do not combine the CSR holder index
that failed to establish a reliable signed speedup. Verify their
interaction on a real 65 MiB path between two small files: two
native small-file batch commits, one separate solo signed commit,
exact large-body SHA and neighboring bytes. Keep existing signed
mutation and fallback coverage. Audit-only, no original-branch
writes or broad memory-bound claim.

Pinned official DF86+DF87 integration engine blob
`537af41e4a1f5121cfc9756e4c127202643f7f05`; the independently
compiled combined candidate is `ae3b15cd6386d73296bf498ae2b20e453654bdbf`.
Seven focused groups passed (1.720 s) and three under the race detector
(4.950 s). The 65 MiB signed transfer exercised the real production size
threshold, with exactly two small batch commits and one separate signed
per-file commit; the large SHA-256 and neighboring payloads all matched.
Fallback was checked at describe, negotiate, upload, and commit; the patch
is not a full-suite or deployment qualification.
