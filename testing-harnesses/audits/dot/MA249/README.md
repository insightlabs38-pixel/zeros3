# MA249 complete: do not combine inspect data from two known versions

**Selected diagnostic correctness fix.** The usual two signed requests can each succeed while a normal writer replaces the object between them. Stock then reports the old descriptor's size alongside the new object's sharing totals. When both response versions are present and disagree, preserve the descriptor-based stats and make sharing explicitly unavailable. Chunk listing retains original offsets and digests; root counts are unknown. No retry, third request, wire change, or write-action change.

The deterministic loopback test stores an independent shared 6 MiB object, reads a 3 MiB descriptor, then overwrites the inspected object before the reachability call. Stock reports 3 MiB body size and 6 MiB total sharing. The patch makes sharing unavailable on summary and verbose paths. Unchanged and version-less legacy responses retain the original behavior. Native 24-test and eight-test race panels, standalone build and vet passed.

This fence binds the two known target revision labels; it does **not** ensure the server's separate current/history/upload/snapshot scans form one atomic view. LR157 models that residual, and MA251 examines the native mutable-root capture. The original no-version response cannot establish a target-generation match, preserved for compatibility.
