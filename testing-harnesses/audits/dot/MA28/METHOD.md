# MA28 audit method

Measured independently: parser read buffer and largest validated payload, lazy diagnostics, repeated manifest handling, short exact DEFLATE reuse, and import-side staging. Keep native full/delta consumed bytes, record order, callbacks, whole SHA, length and EOF, type-specific diagnostics and durable object publication intact. Use valid local fixtures, no external transport or changed formats.

Verification uses fixed Store wire files (full, delta, changes-only, no-op changes, compressed/uncompressed) and a deliberately irregular positive reader. The wide fixture is the same real 515-object export from LR17 and is verified without materializing the wire in memory. Reimport tests charge local existing content verification and CAS reads and hold the stored descriptor exact. Go process allocation is distinct from disk bytes and RSS.
