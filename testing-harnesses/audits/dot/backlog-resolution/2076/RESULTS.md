# Real Hudi COW/MOR selected file-slice closure and physical capture distinction

Actual recent hudi-rs 0.6.0 (native writer released November 2026), base PyArrow25.0.1, both actual default version9 tables with metadata table and indexes. Each uses 340 actual samples of independently Git-verified upstream source rows, two appends, 30 updates and 13 deletes, plus actual MOR compaction. Independent reader exact row/identity expected map, completed timeline, original physical files, in-time capture and later as-of logical restore tests pass. Earlier reference failure retained: it incorrectly required later as-of physical slice identities to equal the original capture; actual MOR file-slice planning included later log files in the older as-of view. A second test-only Python shadowing failure is retained and corrected. No engine change.

| Table/phase | Rows | Selected physical files | Log files | Data slice B at capture | Later as-of added paths |
|---|---:|---:|---:|---:|---:|
|COW append1|170|2|0|17,142|0|
|COW append2|340|4|0|36,537|0|
|COW update|340|4|0|36,684|0|
|COW delete|327|4|0|36,583|0|
|MOR append1|170|2|0|17,141|2|
|MOR append2|340|4|0|36,537|2|
|MOR update|340|5|1|44,353|1|
|MOR delete|327|6|2|52,179|0|
|MOR compact|327|4|0|36,586|0|

No same-path digest/size drift was observed in the corrected panel; the actual distinction is added later log paths, not demonstrated in-place log append. The independent as-of reader filters by instant and returns exact old rows even when later file-slice planning includes additional log files. Thus a logical historical version is not automatically a minimal immutable physical closure. Capture original file bytes at a specific completed generation, or explicitly price later as-of slice closure; do not assume the two are physically identical.

Actual MOR precompaction read-optimized mode returned 340 rows and did not equal its 327-row snapshot. Omitting the selected log files under normal snapshot read produced a real missing-object error, not an exact restore. MOR compaction preserved all 327 rows while reducing the selected current data slice to four base files/no logs. COW and MOR final source archives and every in-time captured snapshot are exact reusable artifacts.

Conservative closure includes the entire actual .hoodie metadata directory (latest COW 104 files/1,371,343 B; MOR105 files/1,255,241 B), large relative to ~36 KiB data slice. Earlier as-of restores copied the complete **current** metadata directory and the later-selected physical data slices, and they all returned exact logical rows; this does not establish a minimal isolated historic metadata closure. In-time snapshots separately preserve exactly the metadata files observed at that phase. Their content-addressed fixture archives demonstrate physical metadata reuse: COW 4,216,726 logical file bytes→1,251,369 unique blob bytes across331 paths/85 blobs; MOR5,145,836→1,141,864 across428 paths/85 blobs. ZIP sizes191,807/181,794; full final producer ZIP219,572/209,745. These are exact artifact content calculations, not native ZeroS3 compression or network egress claims.

Next: native file-tree representation of exact selected Hudi capture, metadata-file closure/dedup comparison, explicit Hudi timeline/reader adapter separate from Delta Lake, and actual archived timeline/cleaner boundaries. No Spark claim (native hudi-rs only); no general Hudi v8/archived/other merge semantics, no new format or default.
