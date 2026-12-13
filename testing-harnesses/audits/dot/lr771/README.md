# LR771: size a no-ledger recheck before implementing it

Use LR769's native 182-record spans to price the amount of
time a fixed byte cap covers. For a 128 KiB cap the example
fits ~393 JSON or ~1,147 compact-v2 records; at an assumed
10,000 records/sec this is ~39 or ~115 ms respectively.
The native spans are one fixture, not limits on frame size
or measured rates on ZeroS3. A slow data upload can make one
end-of-operation proof run out of range on a busy service.

Consider rolling validation outside the final writer:
advance a cut only after an exact same-key proof over the
suffix since the previously checked cut. Never merely refresh
to the current journal mark, which can forget a real delete.
At final mutation, account for changes after the latest proof.
Expired, oversized or invalidated proofs must remain unknown.
The model checks that difference with a tiny fixed cap and
simulated rotation in execution epoch; it is not evidence
that an actual integration is atomic or safe across restart.

Across 137,257 event prefixes the unconditional fresh cut
admitted 910 stale writes vs zero for verified refresh.
These are enumeration counts, not observed rates. A real
token must bind a store execution epoch, the checked
namespace/key and intent, and a hard expiry. A restart
or an unavailable suffix must invalidate the proof. A
shared pre-validation scan only removes work from the
writer if its certified boundary can be enforced atomically.
