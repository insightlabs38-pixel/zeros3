# MA2963 · Qualified write scratch for retained regroup

The standalone patch includes the tested MA2951 read-scratch
baseline and reuses capped, call-local output bytes and row
locations only when a regroup call has another group to write.
Ordinary no-callback appends do not retain scratch. The writer,
group cuts, index publication, and durable-before-unlink order
are unchanged.

Eight focused groups passed normally and under race on the
source-stamped patch (144 exact signed responses each). Two real
abrupt subprocess restarts recovered the expected partial legacy
roster. Exact reapplication, unchanged producer closures, and
Linux amd64/arm64 builds passed. This is not a power-loss test.

The separate [MA2961 benchmark](../ma2961/README.md) measured
49% less cumulative allocation for the incumbent writer on its
wide fixture (all five pairs); one-group allocation was unchanged.
No two-pass path or format change ships in this patch.
