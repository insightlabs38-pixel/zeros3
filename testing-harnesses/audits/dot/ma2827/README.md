# MA2827: standalone small all-raw verifier borrowing

The patch borrows payload bytes only for a fully buffered pack of at
most 256 KiB, after layout and codec validation proves it has no coded
records or dictionaries, and only when neither callback is present.
The verifier still checks every header, logical hash and whole-file
digest. Larger files, coded/dictionary files, and callback paths
keep their original read and proof behavior.

- Native full-verifier publication matched the pinned V1 and V2 file
  hashes, including V2 under race, with 36 exact signed responses.
- Seven focused normal/race groups passed, including native remote
  offload/recall and deep Verify with cache/GET controls. Linux amd64
  and arm64 builds passed; ARM was compile-only.
- The producer closures stayed unchanged, and the patch reapplied
  with no fuzz. [MA2825](../ma2825/README.md) contains measured verifier
  gains for eligible packs; this does not speed ordinary direct PUTs
  or serve object ranges differently.

[Patch](sealed-small-raw-verifier-buffer.patch) · [exactness](raw/byte-proof.txt).
