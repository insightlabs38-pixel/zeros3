# MA4456: bound maintenance write cost of localized Parquet refresh
Only two localized rewrite-heavy fixtures, no repeats of MA4454's 50%
or all-partly-live passes. Test a 90%-live cutoff independently after
prune+GC. See whether excluding the nearly live secondary pack avoids
real carry bytes while recovering most ext4 allocation. Signed actual
objects and deep Verify before and after; normal and race. No policy
or cadence changes to any repository or production store.
