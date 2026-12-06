# MA174: shrink the optional residual encoder's rolling index

**Select this follow-on for the MA173 preview only.** One cleared
anchor table is reused by each serial export. A one-in-eight
content sampling floor applies when the exact base is at least
512 KiB; smaller bases stay dense. Base ranking, digest and length
proofs, version-3 decoder, and ordinary v2 output do not change.

| Full native v3 export, P2 | MA173 dense | Guarded sampled/reused |
|---|---:|---:|
| jq tar elapsed | 196.6 ms | 111.3 ms |
| jq tar allocation | 91.72 MB | 22.22 MB |
| jq tree elapsed / allocation | 148.4 ms / 72.47 MB | 115.3 ms / 22.35 MB |
| LZ4 tar elapsed / allocation | 114.1 ms / 65.93 MB | 66.2 ms / 18.08 MB |

P4 repeated the broad gains: jq tar 191.6 → 123.9 ms and
97.64 → 23.30 MB. Four rotated repetitions per mode and host width.
Retaining the exact dense table alone changed no archive bytes.
Uniform sampling grew the held-out tiny Litestream tar from 3,104
to 3,191 B (+2.8%). Guarded sampling kept it at 3,104 B, passing the
frozen ≤2% wire-growth guard in all 12 cells. jq tar grew by 468 B;
LZ4 tar shrank by 2,516 B. Tiny Litestream tree wall worsened by
2–5 ms despite unchanged bytes, so no universal speedup is claimed.

All 12 final-code archives freshly imported and their exact target
frames and content digests matched. The v2 writer still matched
the old build exactly and that build refused v3. Race, standalone
build and vet passed. Keep the preview off by default; preferred
production-equivalent audit base remains MA172.
