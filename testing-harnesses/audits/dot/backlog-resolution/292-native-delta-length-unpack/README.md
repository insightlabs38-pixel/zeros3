# Native DELTA_LENGTH_BYTE_ARRAY unpack accumulator

**Accepted independent patch** against DF147 exact source. Replace the existing inner bit-at-a-time value extraction in already fully checked miniblocks with an LSB-first byte accumulator. Width limited by original validation to 32, miniblock byte bounds checked before the loop, modular INT32 arithmetic and all consumed/padding behavior remain unchanged. No wire/layout or error semantics change.

Six genuine Arrow22 Parquet V1/V2 NONE/Snappy/Zstd files with DELTA_LENGTH_BYTE_ARRAY on 6,000 real Apache, HDFS and Linux log lines. Actual exact decoded lengths and consumed bytes compare to verbatim original function, valid canonical width0–32 and partial-block cases. Separate stock and candidate native builds produce identical complete recipe/component hashes for all six original files, every native full and selected range exact, logical pages actually used. Interleaved repeated direct decoding ~8–12→3.8–5.4 ms on representative panels, ~2–3x overall and same allocation. Native full encode wall is mixed because compression dominates. Separate focused race test all actual fixtures and width controls passed; producer identity exact. Source replay engine2e70043997783e0eb16c260f04df8d3b0351b17a. Initial width fixture revised to exact valid minima and legal partial miniblocks; stock and candidate actual fixture data identical, corrected candidate normal and race pass. Original initial width fixture preserved. No cumulative patch.


## Complete independent evidence

The numbered evidence-*.b64 files in this directory are consecutive parts of one base64 stream. Concatenate them in lexical order, decode using a standard base64 decoder, verify SHA-256 b6088b70416dd44b5d93f94192661aec20bf275bd3433cb63f00b3920b1fa329, and unzip. The ZIP holds the exact original per-study files (source/tests, patches, raw receipts and fixture instructions). Use the recorded owner pin. This is not consolidated code.

The standalone native.patch is the same exact original patch as native.patch in the evidence archive.
