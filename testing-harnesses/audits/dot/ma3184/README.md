# MA3184 · Archived snapshot keys: memory win at the full signed entry point

All 16 processes matched 7,168 signed descriptor replies. Each opened
four sessions over all 29,126 real CMake archive paths, referencing 96
real stored manifests. Compact UUIDs were held constant. The selected
path shape is authentic, but its manifest reuse is a controlled fixture.

| Key index | Live Go heap | Signed wall / stock | Signed CPU / stock |
|---|---:|---:|---:|
| Stock strings | 14.69 MB | 1.000× | 1.000× |
| Flat arena | 12.46 MB | 1.087× | 1.079× |
| 8-row anchor | 9.02 MB | 1.075× | 1.105× |
| Same stock | 14.69 MB | 1.055× | 1.096× |

Against same stock, anchored wall and CPU paired medians were 1.019×
and 1.012×; the same-code lane includes a large outlier. Signed
allocation was level, and open allocation did not show a stable win.
Closing all sessions released the measured live difference.

Keep the real 39% retained-heap result separate from [LR870](../lr870/README.md)'s
slower isolated lookup. Do not claim timing parity in all workloads or
add a default for opaque keys. Preserve both exact stages. A narrow
guard can choose anchor encoding only when the prepared key set
actually saves space; it needs its own signed fallback and race proof.
