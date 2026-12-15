# MA3452: redo reservation reduces allocation; A/A rejects CPU claims
Each incoming real lost-journal image was synced before timing.
Three alternating labels included two controls with identical code.
Counters proved no reservation in any 128-unit arm or in either
4,096-unit control; the large candidate reserved exactly once.

In the large fixture, cumulative per-open allocation fell from
12.08 to 10.53 MB in all six comparisons. A/A differed by a few
KB. Wall and process CPU favored the candidate in four of six
comparisons, but also favored the other identical A/A label in
four of six. At 128 units, the non-reserving label and A/A showed
similar small wall offsets. Do not promote CPU or elapsed claims.
Exact restored journals, owner state and signed bytes matched
ordinary and race. MA3457 gates the small standalone allocation
patch separately.
