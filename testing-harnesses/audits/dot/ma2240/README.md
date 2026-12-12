# MA2240: Standalone bounded upload-buffer reuse for small pack bundles
Apply the patch with zero fuzz to DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`
(engine blob `35aa81b3156f777d4d929b35fd3ea93998caff60`). It includes the existing
2 MiB singleton mechanism; **do not stack on MA2236 or MA2239**. Patched engine:
`41a50f1ac74c44ffa1fb6e2685f44e8c56fd5d6a`.

Use the ordinary single PUT's buffer for local sealed-pack proofs and read-index
preparation. Bundle guard: at most 16 members and 4 MiB, no larger than ordinary
single PUTs. Singleton guard remains 2 MiB. Prepared read-index backing has a 256 KiB
retention limit per object; if adding an index crosses it, drop all prepared results
and rebuild using the original path after verification. The retention cap is not a
claim about peak memory: constructing one index can allocate scratch irrespective
of the cap. Bundle trailer, naming checksum, independent full remote SHA-256
readback and checks before sparse-stub promotion are unchanged.

Qualification uses real nginx and zstd pinned gzip histories; nginx exercises
an eligible three-pack bundle and zstd stays on the larger-singleton fallback.
A small forced retention budget rejects retention for a valid real pack. Two
repetitions of each lane produced identical publications and restored every
current and historical object after reopen. For an original-vs-new comparison
under the same geometry, see [MA2238](../ma2238/README.md); the 4 MiB singleton
experiment stays separate in [MA2241](../ma2241/README.md).

See the focused/race/build receipts. This is not the full repo test suite or a
default recommendation for wider geometry. The generation script reuses the
historical generator; applying the included diff requires neither generator.
