# Actual Delta Lake selected-version closure and shared multi-base export reference

Independent DF215 outstanding research. Real delta-rs 1.7.0 / PyArrow 25.0.1 producer using 1,070 independently Git-verified source file rows. Actual append, schema merge (added extension), delete, optimize/compaction and two Parquet checkpoints. Original relative partition filenames include URI-escaped slash, percent and space; reference decodes once to the exact local name. Every original file SHA/size, explicit reader feature scope, full JSON log prefix, independent DeltaTable(version) live paths, and exact selected-version copied data/schema/rows matched. All five preserved snapshots replayed independently from the retained actual archive. Both checkpoints' live add sets match the corresponding JSON-reconciled snapshots (v2 5, v4 3). Actual compaction produced six dataChange=false add/remove actions, which still affect physical closure.

| Version | Rows | Live files | Adds/removes | Live data B | JSON prefix B |
|---:|---:|---:|---:|---:|---:|
|0|400|2|2/0|36,941|2,978|
|1|800|4|2/0|79,953|5,137|
|2|1070|5|1/0|106,449|7,349|
|3|1020|5|1/1|105,945|8,889|
|4|1020|3|2/4|63,375|12,488|

The producer's physical compaction reduces the file bytes; not an engine compression result. Initial bounded scope is full JSON prefix, no DV or unknown reader features, no external path, not general checkpoint-only replay. Selected export preserves required latest data/log state for that version rather than promising all historical data.

## Actual four independent incremental restores from one shared reference bundle

Each base selected version was separately copied, exact changed path blobs and subsequent original JSON log entries were applied from one shared bundle, and independent DeltaTable v4 confirmed the exact target path set, schema and all 1,020 rows.

| Base → v4 | Required unique data B | Required original JSON log tail B |
|---|---:|---:|
|0|63,375|9,510|
|1|63,375|7,351|
|2|63,375|5,139|
|3|36,984|3,599|

Sum of independent data+log payloads 252,708 B; shared unique stored data+log payload 72,885 B (71.16% lower unique packaging volume). Shared plan manifest 14,997 B uncompressed; actual compressed reference ZIP 56,326 B. This is archive/packaging dedup, not a claim of reduced aggregate network egress to four receivers (each still needs its required bytes, and full ZIP download vs separate compression is not an apples-to-apples network comparison). Shared target blobs and common log tail are counted once for the reusable artifact. No new native format, transport, protocol or production Delta reader.

The complete actual historical producer archive remains retained (138,292 B exact SHA256 37f2d76de68d988cbc492844019d7dac5eca4972fcafa512b3c5ef5c53c3cda0); shared archive exact hash in archives.sha256. Source scripts, independent replay/checkpoint/row evidence and producer dependency hashes retained. Next: native test-only ZeroS3 file-tree generations and exact incremental native bundles of these selected closures, then evaluate a native read-only adapter. Hudi requires its own timeline/file-slice model, particularly MOR log merge and completed-instant ordering; no Hudi support inferred from Delta.
