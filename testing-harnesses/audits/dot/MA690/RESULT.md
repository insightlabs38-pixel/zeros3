# MA690: exact packed-only migration regressed the first warm graph implementation

DF55 stock source; fresh native cache seeded from exact LR337 TypeBox and Vue core, all repeats verify the stable complete graph signature against cache disabled. Two passes of eight measured graphs per mode and family; baseline and following A/A alias intentionally leave the bundle on disk but do not route any read to it. The migrated mode discards all original loose entry bodies, loads the serialized 49 byte/index-row bundle, and is the only mode routing reads through the bundle. Native cache decoding, write code and entry recency code stay unchanged.

| Family | Loose entry bodies | Indexed packed bodies | Native baseline A/A (ms per 8) | Migrated (ms per 8) | Baseline → migrated allocation |
|---|---:|---:|---:|---:|---:|
| TypeBox | 5,042,176 B | 864,256 B | 449–578 | 2,087–2,206 | 572 → 977 MB |
| Vue core | 1,388,544 B | 696,320 B | 278–290 | 1,344–1,454 | 240 → 455–458 MB |

Counts are ext4 file blocks including the packed index, not inode-table/directory bytes. Every migrated pass wrote zero entries and preserved the full graph and option hit totals (697 or 124 per graph), but that gate does not establish that all other kinds stayed warm. Packed migration reports 9,688 TypeBox or 1,736 Vue reads per repeat. Prior packed-with-loose MA682 recorded 8,472 or 1,488 through a simpler index, so neither deleting files nor the index itself has been isolated by this result. Run MA691 with the same index in all four arms before making a causal claim. No storage/default recommendation from MA690.
