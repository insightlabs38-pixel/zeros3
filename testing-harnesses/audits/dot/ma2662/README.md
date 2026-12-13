# MA2662: shared remote reader lifetime on the sealed DF88 bundle

A store handle should not close the cached remote client while another
same-process handle for that root uses it. MA2608 reproduced the original
cancellation and qualified a per-root lease on the earlier DF88 pin.
MA2662 rebases the same four hunks on MA2658; it does not change the remote
protocol, cache geometry, format or explicit administrative client rotation.

Base: MA2658 engine blob `344741835c6bc6940fc14c92275758a88a195155`.
Apply `remote-lease-sealed-addon.patch` with `patch --fuzz=0 -p1` to
that source. The sealed engine blob is
`08e30b356717300a57ef320b3161841642a3e766`. The rebased pre-stamp patch
is provided separately for inspection and is not an additional patch.
Regeneration touched only the source map and producer stamp; producer
closure sums did not change. `run.sh` is the original workspace launcher.

Put the three delivered test files beside the pinned owner's Go tests
(in particular DF55, DF86 and DF88). The commands in `run.sh` select nine
test groups: twice normally and again under the race detector. Independent
producer identity and cgo-free Linux amd64/arm64 builds are recorded.
The new actual-Store test observes an admitted fill during final close:
opening the same root waited, opening another root succeeded, and the
reopened client served an exact prior object. The other shared-handle
case verifies that closing the writer neither cancels a reader's range
request nor changes its bytes. The DF88 controls cover short/failed
responses, concurrent admission/settlement, and warm-cache restart.
There is no whole-suite claim.
