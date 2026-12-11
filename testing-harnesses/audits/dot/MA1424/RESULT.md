# MA1424: allocate the raw sampler's compressor only for real work

Standalone DF71/72 patch. Keep a raw sampler's configured block size and construct the compressor on its first successful payload read. Memo-only passes, probes rejected by the byte budget, and failed reads do not construct it. Fresh probe inputs, codec settings, sample order, accounting and decisions remain unchanged. This patch does **not** change the liveness validity of a cached estimate.

MA1423 found about 749 KB allocated by the current eager setup even for a one-candidate memo-hit screen; this is once per screening pass, not a per-pack saving. The clean candidate's reused screens allocated 576 bytes in every measured repeat at block settings 0, 13 and 16. Fresh estimates and sampled-byte counts matched eager construction bit-for-bit under the same settings, and a zero-budget control left the compressor unconstructed. No speed or change to pack storage is claimed from the allocation counter alone.

Qualification passed: 23 normal and 23 race tests (including actual deferred compression and live serving), both recovery cuts in each mode, both Linux targets, unchanged producer keys and zero-fuzz source SHA-256 `4025e3d4bb0928f60e0745fbe955d0c3d9606ae303157efa2d15bf871bff4f83`. This was targeted qualification, not the full root suite.
