# MA4568: final restore directory walk needs no file sort

With 24,576 actual directory entries across seven directories the
bounded reader fsynced the same directories in exactly the same
lexical order, ordinary/race. Ordinary median allocations were
5.43 -> 2.83 MB; allocation calls about 73,856 -> 50,745.
Four ordinary walks were 8.4–10.7 ms stock versus 4.5–7.9 ms
candidate. These were separate warmed fixture runs, not a latency
distribution for real packed-store restore. Missing and
non-directory roots retained existing behavior. The candidate
changes no fsync requirement or publication timing. MA4580 supplies
the uncoupled clean qualification; MA4578 is the pack-heavy holdout
for the separate copy-scratch improvement.

The staged directory tree was on tmpfs. MA4602 separately checks
ext4 and tmpfs with alternating same-process trials.
