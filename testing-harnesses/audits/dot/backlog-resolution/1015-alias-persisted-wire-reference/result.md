# 1015 — actual persisted fork-identity sidecar wire and point overfetch

Two actual same-store forks, 2,001 source rows each, independently produced and deeply verified. After real source edits and destination overwrites/deletes and reopening the store, every original destination manifest was freshly read from native storage by its actual original UUID/SHA. All four sidecar group sizes in each fork were then parsed from the actual on-disk sidecar file, checked against full file SHA, source snapshot ID/hash, destination name, contiguous group coverage, group digest and lengths, then each group read by file offset and its complete exact original manifests reconstructed. All 16,008 row-group replay cases after reopen plus 1,024 actual point-group probes passed, and native deep passed. No live alias format.

| Group rows | Total actual allocated sidecar bytes, both forks | Compressed payload bytes for 128 point probes, fork1 / fork2 | Full group verification wall for 128 probes, fork1 / fork2 |
|---:|---:|---:|---:|
|1|548,864|12,715 / 12,710|2.23 / 3.10 ms|
|16|303,104|147,939 / 148,531|27.16 / 21.10 ms|
|64|278,528|552,492 / 555,034|68.74 / 77.05 ms|
|256|270,336|2,145,365 / 2,151,817|245.50 / 1,386.11 ms (noisy)|

Native target raw logical manifest bytes for the same 128 probes=10,880 per fork. This is compressed group byte overfetch, not device I/O; point oracle intentionally verifies all rows in the selected group, showing large-group overfetch and redundant source-manifest resolution. Actual open/index verification ~0.17–1.80ms. Group64 saves ~8% of sidecar allocation compared with group16 but costs ~3.7× group payload bytes under this point trace. Group1 storage much worse. Next isolate verified group digest and row-offset lookup with just the requested source manifest reconstruction, rather than verifying all unrelated base rows repeatedly; native direct point-read comparison and group-cache locality remain open.

The wire and exact destination identity gaps are resolved in this read-only reference, not full production fork lifecycles. All original native destination and base records remain present. Do not equate incremental sidecar cost to whole store savings or infer support for pruning, base deletion, virtual history publication, representation/authority roots or materialization. No production patch.
