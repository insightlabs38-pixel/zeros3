# MA2889 — Qualified bounded authority-group seal reservation

Independent clean patch for the exact closed DF91 engine. The writer
reserves the exact list payload and the reader reserves the validated
descriptor count only for 64–65,536 entries. Tiny or unusual groups
continue to grow as stock. The serialized group/frame bytes, CRC,
publication locks, durable write, and trailer paths are unchanged.

Normal and race each passed four selected native groups, including
the default grouped/legacy transition and 24,000 real ext4 record
publications with the exact same sealed group bytes and all 96 signed
ranges. The patch reapplied with no fuzz, producer closures were
unchanged and Linux amd64/arm64 builds passed.

[Standalone patch](sealed-df91-group-seal-reservation.patch) ·
[Byte proof](raw/byte-proof.txt) · [Builds](raw/build-artifacts.txt).
[MA2885](../ma2885/README.md) gives independent writer and full
group-index reload timing; do not read those as GET speedups.
