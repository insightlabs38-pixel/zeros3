# MA2836: raw-only direct rows remove the cached index cost

Two independently verified physical V2 raw packs were decoded through
stock, aligned 44-byte, raw-only 40-byte, and anchored layouts. All
preflight full digests, decoded rows, point checksums and scan checksums
matched.

| Cached CPU | 44-byte aligned | 40-byte all-raw | Anchored |
|---|---:|---:|---:|
| 4,096-row point probe | 1.160× | 0.566× | 11.875× |
| 210,434-row point probe | 0.940× | 0.468× | 5.811× |
| 4,096-row scan | 1.289× | 0.522× | 1.081× |
| 210,434-row scan | 1.068× | 0.491× | 1.018× |

The 40-byte arm won all six pairs in every cell. It retains the full
digest and derives the logical length and codec only after proving
all rows are raw, equal-length, and fit in the offset width. It is not
a general row codec and does not yet imply a retrieval win.
[MA2837](../ma2837/README.md) measures executable file bytes and warm
local payload retrieval independently. [Results](raw/summary.json).
