# Actual native ZeroS3 file-tree generations and incremental bundles for Delta closures

Exact immutable owner DF215, stock test-only zero-dependency Go log reconciliation, no production patch. Matches every actual Delta producer version's live data paths/sizes/SHA and original JSON prefix, including six compaction dataChange=false actions. Five native file-tree generations built from exact changed files only; all native root/file bodies exact and full deep pass. Four separately imported actual full native base bundles followed by native incremental base→target bundles, exact target generation commitment and original physical data+log bytes; independent DeltaTable external reader on each imported native result confirms all 1,020 rows and schema (3 live files), Go and external exit0.

| Base Delta version | Actual full native seed bundle B | Actual target incremental bundle B | Delta native chunks | Delta native payload B |
|---:|---:|---:|---:|---:|
|0|26,550|55,590|7|73,973|
|1|58,840|54,556|6|71,814|
|2|77,645|53,549|5|69,602|
|3|77,029|36,450|4|43,211|

Exact actual full target native bundle 56,792 B, 8 chunks, 76,951 native uncompressed payload B. Incremental savings vs full target bundle vary ~2.1%,3.9%,5.7%,35.8%. Sum independent actual native delta bundles 200,145 B; the separate 2073 shared external-data/log reference bundle is a different format and not directly comparable (native root bundles carry native generation authority and records). This establishes compatibility of existing native file-tree generations and exchange with exact selected Delta closures. A production Delta-aware reader/API remains a separate architectural direction, particularly checkpoint replay, deletion vectors, schema mapping, and Hudi's timeline/file-slice semantics. No new native format/default or ordinary row-view assumptions.
