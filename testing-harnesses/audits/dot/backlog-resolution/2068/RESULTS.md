# Actual metadata witness scale and multiple-live-record proof

Corrected test-only fixture uses native tierMove before checking actual cold metadata primaries. Original hot-primary fixture failure retained. Exact same 2061 native candidate normal reference0. Actual 512 and 1070 distinct native live manifest metadata primaries, one genuine cold pack with all those live manifests in each cohort. Every incumbent observed/non-observed usage field equals. Exact hot relocation of the first witness makes the prior advisory stale, but the fresh scan correctly keeps the same pack for 511/1069 remaining live manifest records and chooses another witness. Actual original object sample bytes and native full deep pass. No authority modification.

Six alternating pairs of eight actual usage scans per arm:

| Roots | CPU observer-off → witness ms | Wall ms | Alloc B |
|---:|---:|---:|---:|
|512|0.602→0.747|0.599→0.743|1,408→1,408|
|1070|1.063→1.416|1.054→1.414|1,408→1,408|

No cumulative allocation increase, but 24–33% isolated usage scanner overhead from calling the observer for every manifest in a pack, approximately 18–44 microseconds per scan at these geometries. A first-witness-only callback can avoid most unnecessary repeated map work while preserving the exact same chosen primary and all original usage counts. Hold current 2061 admission briefly; independent 2080 successor against the same owner (not against cumulative work) changes only callback frequency and repeats both actual native full and multi-metadata controls.
