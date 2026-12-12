# MA1982 — reusable backup sparse-copy scratch

[MA1980](../MA1980/) found that the old sparse copy allocated 1 MiB
per regular file even if it had no data extents. This patch keeps
one lazily grown buffer in each serial operation, capped at 1 MiB.
An all-hole extent still hashes as logical zeros without writing
them; data-range reads and writes, SHA-256, mode, sync, close and
per-file/operation error handling remain in place.

Capture and restore share the helper, not the buffer instance.
Independent single-file callers borrow from one local buffer.
Extent discovery and filesystem fallback retain the original
semantics. No format or managed remote policy change.

The ext4 test captures and copies six exact files, including empty,
all-hole, unaligned ends, and dense controls, verifying physical
block allocation, full inventory, logical SHA and the workspace cap.
Managed backup, reader/local copies, owner restore, bundle retention,
legacy adoption and sealing passed against a local signed test server.
Eight focused tests, seven under the race detector, and both Linux
builds passed. Engine Git blob: `8dd152197ac742b5c24df41b54335031032b1f30`.
