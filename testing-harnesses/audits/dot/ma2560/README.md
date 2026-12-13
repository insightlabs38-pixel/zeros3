# MA2560: keep the already-verified one-chunk result allocation-free

Deep reachability has already verified each referenced chunk. The later
whole-object collector presently prepares reference scratch and probes
the table even when one manifest chunk has the exact whole-object
digest. Both old paths (missing/invalid and matching valid) return
without queuing work, so move the existing equality decision just
after the malformed-digest check. A nonmatching single chunk, empty
root, or multi-chunk root still follows the exact old path. The fix
does not remove any chunk, representation, locator or manifest check
from reachability. Compare the whole proof on the existing 120k-root
fixture and the literal branch matrix against the same engine.

Do not promote: the official ordinary deep Verify enables
`keepWholeOnly`, whose MA2484 retention gate discards matching
single-chunk roots before this collector runs. In other words, a
direct 120k-root collector replay would demonstrate removal of work
the shipping path already avoids. Leaving the native replay staged
but unscheduled preserves resources for MA2561's actual Verify path.
