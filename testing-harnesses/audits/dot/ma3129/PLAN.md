# MA3129 · Release each target's warm estimates after its last consumer

First establish MA3127's actual last-block retention. Warm verification
and predicted singles read previous estimates before the normal target
loop. `regionCands` is their final discovery consumer; the encoder uses
its own verified/trial programs, not the estimate table. Audit the
literal caller set first. Then compare per-target estimate expiry
using the captured candidate roster to a single phase-end release.

Measure unconsumed raw arrays over the entire block, future matching,
and warm/cold time with unchanged work choices and exact option graphs.
Avoid adding a persistent budget ledger, and retain MA3127's simpler
boundary if deleting per target is not useful or makes short plans
slower.
