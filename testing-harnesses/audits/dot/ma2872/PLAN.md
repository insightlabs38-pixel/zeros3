# MA2872 — Bound transient run-open metadata buffers

A persisted locator open temporarily keeps a full raw fingerprint
and bucket section alongside the final typed arrays, plus grows its
descriptor table incrementally despite exact geometry. Compare stock,
exact descriptor reservation, 64 KiB streaming metadata CRC/decode,
and their combination. Keep metadata bytes, checksum ordering, endian
conversion, read-error semantics, bucket checks and publication fixed.

Use existing native ~32K-row run files plus genuinely auto-created
million-record-threshold runs, charging opening, mapping and close.
Compare every typed descriptor, fingerprint and bucket boundary, not
just aggregate sizes. Separate native run-open gains from complete
startup and any future patch.
