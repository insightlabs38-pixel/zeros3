# MA4762: hard process exit after authenticated grouped carry

Use the independently qualified MA4760 patch. Parent owns the
signed mock remote. Child runs the actual offline repack and exits
without running cleanup at four hooks: before replacement fsync,
after publish, before obsolete removal, and just after removal.
Verify the new grouped transport executed before each exit and
parent can signed-read and deep-verify all survivors afterward.
Retry to the exact stock canonical pack, offload it, preserve old
and new bytes during grace and collect exactly the old object.
Use ordinary/race processes and exact binary fingerprints.
