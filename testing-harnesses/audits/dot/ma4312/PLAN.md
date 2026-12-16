# MA4312: selective page-local verified LIST manifest batch experiment

MA4308 showed that ≤256 B gap batches trade modest absolute extra
bytes for fewer native ReadAt calls under dense or interleaved sealed
manifest placement, but not for gappy objects. Try the factor in
signed LIST itself, on the scratch-only MA4300 baseline. Preserve
byte-identical lexical XML and continuation, verified creation time
from original digest, no manifest-cache insertion, and bounded
scratch/handles released before writes.

Plan at most 64 misses from a window of namespace entries, only hot
sealed pack primaries, require runs at least four, a 256 B gap and
64 KiB span cap, and bound per-page extra bytes. Decode before
buffers can be reused. Fall back via the original per-entry path
for uncertain locators, cache hits, stale snapshots, retired
chunks or any parse/read failure. Never reuse body bytes, rewrite
packs, weaken verification, or use this diagnostic as a default.
Measure actual signed response CPU and time, bytes/calls, and
dense, interleaved, gappy and small no-benefit controls.
