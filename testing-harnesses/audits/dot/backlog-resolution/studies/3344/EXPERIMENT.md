# Native storage comparator against established shuffle transforms

Same actual pinned U8/F32/F64 source stream as 3339, same 32/64/128-row groups and actual native checksum arrayZstd, compare raw, byte shuffle (Parquet BYTE_STREAM_SPLIT equivalent primitive order) and bit shuffle with exact inverse, equal 176-byte entry charges. External actual PyArrow BSS producer and Zstd3 byte/bit/split-shuffle controls 3343. Required comparison before claiming native plane compression advantage over existing logical column storage. No new native source patch; exact DF235 source only.
