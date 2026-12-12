# MA1987 — retain a bounded trailer during remote verification

The entire object still passes through SHA-256. Regular packs
have no bundle trailer and use the hash writer directly. For a
bundle, the exact suffix stays in a lazy window capped at 1 MiB.
Only a trailer crossing the ring boundary is copied. Every HTTP
retry resets SHA and window state; ordinary body length, SHA-256,
footer, JSON and exact member checks keep their original order.

Verification of a valid bundle against stock bytes was checked
across five write chunkings, including 1 B, 32 KiB, an oversized
write and a single write. Existing signed loopback managed backup,
restore, sealing and bundle retention passed. Eight focused and
seven race tests, zero-fuzz patch apply, both Linux builds.
Engine Git blob: `f37988060683af100c90ee30c43e0a4e686e9e12`.

[MA1984](../MA1984/) retained writer-phase measurements and controls.
No change to the remote wire format or stored objects.
