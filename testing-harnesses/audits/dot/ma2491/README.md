# MA2491: qualify the exact large commit-row encoder in a signed transfer

Use MA2489's byte-identical encoder as a separate incremental patch on top of MA2473. Limit the faster formatter to an adequately large list of ordinary hex rows; keep Go JSON for metadata and all fallback cases. Inspect one real signed remote commit with 1,024 legitimate repeated descriptors and compare its original request bytes with Go JSON, verify decoded destination object exactly, and retain bulk, empty, duplicate and race controls. No wire-format or negotiation changes, no transport timing claim. Do not apply this incremental diff directly to the original DF84/85 engine.

## Result
Exact incremental candidate 4397f3af1f50c79621536b4ffbd0ca95095f76da reapplied with zero fuzz. All five focused and two race tests passed. A real 1,024-reference signed commit sent the same bytes as Go JSON and transferred the repeated chunk once, restoring the exact object. Bulk, empty and duplicate controls stayed intact. The MA2489 serialization benchmark is separate and should not be described as transfer speed.
