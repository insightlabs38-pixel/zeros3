# MA1626: qualified oversized manifest encode-once patch

Pinned DF73/74 `6a060cad098a2347326645d02fff33bf072a0d93`,
engine blob `e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5`.
[Standalone patch](manifest-spill-encode-once-df7374.patch).
Applicable independently of the multipart and history patches.

Reuse the encoded bytes when the manifest must be a separate file.
The pending segment records still flush first; overlapped loose
ingest is still joined. The same SHA-256 is recorded in the same
journal format. The cutoff, exact encoding, pin registration,
temporary-file write, directory sync and publication order are
unchanged. [MA1625](../MA1625/RESULT.md) measured 10% fewer allocated
bytes for JSON and 4.9% for compact file-backed transaction COPYs,
with matching inline controls and no consistent CPU gain.

Normal and race runs each checked 8 signed PUTs, 40 signed COPYs,
48 exact signed post-reopen ranges and 4 additional exact signed
ranges on small objects with oversized metadata, forcing an
actual deferred segment flush. JSON and compact encoding, split
and transaction modes, and the single-barrier control all passed.
Both Linux builds and zero-fuzz reconstruction passed with an
identical producer checksum table and regenerated source seal.
