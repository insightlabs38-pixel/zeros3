# Exact Parquet hybrid bit-packed run reference

Held strong native-reference microarchitecture idea. Genuine Arrow22 V1/V2 NONE/Snappy/Zstd dictionary files from public Apache/HDFS/Linux log records, each 18 actual pages, 18000 logical values and12000 bit-packed values including pad. Compare exact original native hybrid decoder, alternative checked word loads (fallback original near tail), and sequential byte accumulator. Complete decoded values, original run headers, stored padding and bytes consumed all exact. 64 full panel decodes, three interleaved repeats. Allocation neutral (~4.742MB/2304 allocs). Accumulator median wall generally 3.9–4.9ms versus original5.4–10.3ms, word-load mostly between. Preserve original zero-width special case and existing valid bounds/RLE behavior. Native independent successor with complete recipe/whole/range qualification warranted.


## Complete independent evidence

The numbered evidence-*.b64 files in this directory are consecutive parts of one base64 stream. Concatenate them in lexical order, decode using a standard base64 decoder, verify SHA-256 98c8372a2af6117464469c71936d3a63d729df3748fa5ffaee52e73110f0f325, and unzip. The ZIP holds the exact original per-study files (source/tests, patches, raw receipts and fixture instructions). Use the recorded owner pin. This is not consolidated code.
