# MA2926 · List live authority directly instead of building two maps

Authorization for existing grouped contents is already indexed.
The sorted authFiles result currently materializes both a live
and deciding map, then converts them into output. Under the same
read-lock snapshot, filter canonical loose records by indexed
membership and append the present group digests directly. Test
a one-pass growth strategy and one exact live-count reservation.
Keep all directory/error, tomb-shadowing and ordering decisions.

Use a true ext4 24,000-pin store against the MA2909 bundle, plus
small real legacy/shadow fixtures and a 90%-tomb control. Compare
exact sorted digest sequences and signed survivors. Price the
authFiles listing component without claiming identical speedups
for full Verify or GC. Hold the count reserve if sparse or mixed
pressure erases the memory benefit.
