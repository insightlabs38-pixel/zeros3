# MA28 audit method

Measured independently: parser read buffer and largest validated payload, lazy diagnostics, repeated manifest handling, short exact DEFLATE reuse, and import-side staging. Keep native full/delta consumed bytes, record order, callbacks, whole SHA, length and EOF, type-specific diagnostics and durable object publication intact. Use valid local fixtures, no external transport or changed formats.
