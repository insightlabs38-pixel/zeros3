# MA2937 · Don't list the entire store for one Copy or Restore

The shared reachability constructor builds a sorted authority roster
for observe/finish. The single-object availability proof calls
neither method. Give it the same closure scratch without the roster.
Keep all original point loads, verification, component length
checks and ordinary namespace fallback. Those point loads still
refresh the deciding group index. Full scans keep listing/damage
reports. This benchmark already uses MA2929's faster listing.

| Native ext4 inventory | 16 copies + 6 restores, paired wall | Paired CPU | Paired allocation |
|---|---:|---:|---:|
| 256 objects / 224 authority | 0.866× (7/7 lower) | 0.587× (7/7) | 0.350× (7/7) |
| 8,192 objects / 7,168 authority | 0.205× (7/7) | 0.050× (7/7) | 0.0134× (7/7) |

The wider native Copy/Restore rounds had medians of 62.9→12.7 ms
elapsed and 24.47 MB→328 KB allocated. In the 96-check isolated
availability lane the wide allocation was roughly 102 MB→343 KB;
this is not end-to-end HTTP throughput. All 88 signed destination
and restored ranges, object identities, and physical authority
trees matched. Original sources include ordinary roots as controls.
Qualify the clean standalone patch separately in MA2940.
Reproduce with `bash ma2937/run.sh`.
