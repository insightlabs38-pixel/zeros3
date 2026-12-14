# MA2886 — Exact fused serialization on genuine authority group tails

Both default-size sealed ext4 group tails matched byte-for-byte,
including SHA entries, varints, frame checksum and trailer offset.
The small eight-entry prefix control also encoded identically.

Complete fused serialization used 0.188× CPU and 0.141× allocation
versus original framing on native group payloads; independently
reserving the payload used 0.463× and 0.458×. Fused CPU improved
all seven paired native and small runs. This isolates serialization,
not disk sync. [MA2891](../ma2891/PLAN.md) charges actual durable
seal append against the already-qualified reserved writer.
