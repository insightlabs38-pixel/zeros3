# MA826: reusable Git inflater clears the native evidence gate
Parsed and resolved the four independently verified **1,024-object** Git/Libarchive pack fixtures plus four pinned SHA1/SHA256 OFS/REF controls. Each variant produced exact entry records, offsets/CRC, IDs, totals, and sample payload bytes. Both parse and resolution passes still run; no zlib/Adler/extent validation removal, no cached resolved objects. Mode 1 reuses the flate decoder via standard Reset in the already-owned reader.

| ordinary history fixture | CPU vs incumbent | allocated bytes |
|---|---:|---:|
| Git OFS | 0.582× | 0.243× |
| Git REF | 0.530× | 0.242× |
| Libarchive OFS | 0.521× | 0.215× |
| Libarchive REF | 0.494× | 0.214× |

All 28 real-fixture pairs improved both CPU and allocation. Small legacy controls were stronger but not the decision base. Copy scratch alone saved <2% bytes; its extra persistent per-reader scratch (32 KiB) and mixed incremental CPU did not warrant including it. Inflater reuse has its own retained per-pooled-reader workspace; do not equate aggregate allocation with live peak. Clean validation [MA829](../MA829/PLAN.md) includes exact consumed stream extents and CRC (concatenated valid streams), native representation and index paths, and ordinary in-process concurrent reuse under race. Not yet a qualified product patch. [Raw](raw/matrix.log), [ratios](raw/ratios.txt), [official Git fixture receipts](../MA820/raw/fixtures.log).
