# MA2934 · Reuse buffers in the two same-tier Repack proof loops

The two loops verify and immediately discard returned bytes.
Use the existing bounded per-worker pack scratch without changing
which copy is checked, the checksums, codec validation, error
order, or sealed output. The tier-placement branch uses a different
read path and is intentionally untouched; so is the encoding path,
whose payloads escape the read.

Seven interleaved ext4 pairs per real codec lane. Every command
selected 33 source packs, wrote three replacements, verified 109
already surviving packed copies, and proved 309 carried records.
The blocked lane explicitly found blocked records after reopening.
The authority/pack trees and all 288 signed reads matched.

| Both proof loops | Allocated bytes | CPU | Elapsed |
|---|---:|---:|---:|
| Raw | 0.816× (7/7) | 0.852× (6/7) | 0.923× (5/7) |
| Blocked | 0.859× (7/7) | 0.906× (6/7) | 0.926× (6/7) |

Both independent variants reduced allocations; the initial/final
proofs alone each saved about 9.2% raw and 5.4%/7.4% blocked.
These are full Repack measurements on the given stores, not peak
memory, cold disk or a guarantee about elapsed time. The rejected
fixture used object hashes instead of actual component IDs for a
duplicate pack; only the corrected native paired run is counted.
Reproduce with `bash ma2934/run.sh`.
