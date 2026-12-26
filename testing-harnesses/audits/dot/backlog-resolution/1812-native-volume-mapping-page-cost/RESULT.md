PASS actual original native DF207 mapping pagination cost. 4096/16384/65536 real fragmented zero/data extents, source-derived physical body samples exact and native deep. Full sequence identical via one unbounded mapping call and repeated native1024-range pages. Median over three rotations:
|native ranges|unbounded pages|1024-sized pages|one wall ms|paged wall ms|one alloc MB|paged alloc MB|
|---:|---:|---:|---:|---:|---:|---:|
|4096|1|4|.296|.849|1.403|3.175|
|16384|1|16|1.268|11.464|6.786|38.511|
|65536|1|64|9.202|70.123|27.847|194.411|
Both arms retain complete native output for fair exact comparison; not a bounded output design. Strong repeated page work justifies1814 same #373 candidate reusing immutable candidate union with bounded result, contingent now eligible. Current DF211 volChanges already refactored open root wrapper but still derives union each call; if eventually integrated, use actual DF211 helper and preserve external pagination semantics. No public default change or cumulative.
