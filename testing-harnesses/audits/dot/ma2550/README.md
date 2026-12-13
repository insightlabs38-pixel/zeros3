# MA2550: qualify exact-size whole-member concatenation

Reserve the known length once when joining multiple native proof
worker blocks. Borrow the lone nonempty block only because planning
and hashing read the members without mutating them. Use actual native
multi-chunk copies to reach four proof blocks without an oversized
physical corpus. Compare exact whole-proof reports in A/B/A order,
then run the official fail-closed checks and race subset. Memory is
the first objective; no stronger timing claim without stable controls.

Result: on the native 3,073-root fixture, total phase allocation
consistently fell from ~4.52 to ~4.20 MB. Four further A/B/A
replicates kept exact reports and the allocation win, while candidate
wall time sat within the two control medians. No pipeline speed claim.
Both official damage-equivalence tests and their race subset passed.
