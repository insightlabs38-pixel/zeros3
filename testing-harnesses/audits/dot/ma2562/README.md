# MA2562: remeasure preselecting real representation jobs at 120k roots

Earlier MA2452 exact proof and MA2455 native timings on the immutable
DF87 preview targeted the second representation pass. The official
DF86/87 close still sorts every live UUID and allocates an outcome
before checking each UUID against the one directory listing. Select
only live, not-already-faulted entries before allocating outcomes.
Keep the non-ENOENT fallback and the existing sorted report order.

Qualify this independently of the manifest digest indexes. Compare
full deep Verify stock A/A/candidate on the actual 120k-root store
and recheck mixed represented/raw objects, unrelated root files,
ENOENT, and listing failure. Report full-store rather than isolated
job-array timings; do not fold this into a default before testing.

The actual 120,000-object, no-representation fixture returned identical
full Verify JSON in all nine arms. Median allocations were 232.0 and
232.1 MB for the stock controls, 216.0 MB for the candidate. Wall time
was noisy across the stock controls; the qualifying result is a
repeatable 16 MB reduction in cumulative allocation, not peak RSS.
The separate real represented case and both missing/failed directory
listing controls matched the exact stock report.

All five focus groups and the four focused race groups passed,
including healthy represented/raw data, both listing controls, and
the existing whole-object logical and late-removal damage tests.
