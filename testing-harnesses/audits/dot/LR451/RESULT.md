# LR451: immutable multipart geometry is feasible; transport still untested

The extent fixture builds a 32,813,195-byte composite from three
verified release archives, their repetitions and a trailer. At three
geometric part sizes, a single pass produced exactly the independent
whole-object and per-part digests, including an exact independently
re-read middle/tail part. The default 16 MiB cut produced two parts,
with a 16,035,979-byte tail.

The one-pass walker used 65,536 bytes of explicit reusable payload
scratch; it did not also materialize all part buffers. The independent
comparator did assemble the full object, so this is not process peak
memory or a production upload saving. Smaller cuts are geometry
controls, not S3 multipart limits. No network transport was called.
Next test replayable readers with the exact existing signed local
fixture, measuring a separate client process while preserving retry,
completed parts and whole-object read-back proof. Do not just pool
the incumbent buffers across asynchronous request ownership.
