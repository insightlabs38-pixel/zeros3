# F24-I003 actual ordinary direct bounded spill producer (not GC)
Earlier 138/324 retained complete native digest table then tried more compact consumer. This test-only producer uses actual complete native eachLiveManifest verified enumeration and one manifest at a time, directly creates sorted digest/length fixed-capacity scratch runs without first constructing native reachability digest table. Every ephemeral run SHA+length verified before read, strict order/length consistency, bounded fan-in8 merging, final independent exact full native table equality on healthy ordinary no-paged/no-authority/no-multipart fixtures from genuine source slices (4,096 objects, selective overwrite, retained snapshot; high vs low chunk sharing). Original full deep before, native manifest verification throughout. No use for collection or action before verification; scratch files owned by test only. Native seen UUID map and per-manifest list are still retained by eachLiveManifest; explicit buffer/fan-in bound not total process memory. Record disk bytes written, final bytes, runs/passes, process cumulative allocation and wall, and exact original digest/length set. No production or authoritative GC path change, no format/validation change. A direct complete producer design across other root categories, representations and concurrency remains separate.

## Result
# 1005 — direct ordinary native manifest spill reference

Exact DF171 owner, no production changes. Both actual native healthy source-derived stores passed all six bounded runs after deep verification; each has 4,096 current objects, 512 replaced versions and one retained snapshot. Each visitor enumerated 4,608 manifests and 4,608 digest/length references. The final sorted digest/length set independently matched the complete original native table in all 12 runs.

| Mode | Distinct | Rows per run | Runs incl. merge outputs | Passes | Scratch writes | Final bytes | Cumulative allocation | Wall |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| many | 4608 | 128 | 42 | 2 | 552960 | 184320 | 11.96 MB | 40–55 ms |
| many | 4608 | 512 | 11 | 2 | 532480 | 184320 | 10.54 MB | 38–39 ms |
| many | 4608 | 2048 | 4 | 1 | 368640 | 184320 | 9.45 MB | 33–35 ms |
| shared | 144 | 128 | 42 | 2 | 193280 | 5760 | 10.66 MB | 36–39 ms |
| shared | 144 | 512 | 11 | 2 | 52480 | 5760 | 8.67 MB | 34–35 ms |
| shared | 144 | 2048 | 4 | 1 | 16640 | 5760 | 8.20 MB | 30–34 ms |

Repeated final SHA256 identical for each store across all three caps. The direct producer precedes construction of the complete native comparison table. The record buffer and merge fan-in are bounded, not total resident memory: native enumeration retains seen UUIDs and one manifest, and the run catalog grows. No comparative native wall/alloc baseline, no cross-root/paged/authority/concurrent GC validation, no new production path. The next question is the complete root-category producer and real scaling crossover, rather than adopting this as a replacement on these small fixtures.
