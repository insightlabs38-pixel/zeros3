# Native Parquet hybrid bit-packed run accumulator

**Accepted independent patch** on DF147 exact source, successor293, separate from292 delta-length decoder. Original full checked bit-packed run bound and width<=32, zero-width and RLE branches unchanged, return every original valid value and final padding with exact consumed bytes. Replace repeated byte-wise unpack calls in each nonzero-width run with one sequential LSB-first accumulator; independent unpack helper and other callers untouched.

Genuine Arrow22 V1/V2 NONE/Snappy/Zstd dictionary files, 18 actual pages and 18000 logical values/12000 packed values including padding each. Compare entire decoded values, run metadata, padding and consumed bytes against verbatim stock. Valid packed widths0..32 and varying full/partial padded groups. Separate actual native stock/candidate full encode yields identical original recipe and every component digest for all six real files; native full and ranges exact. Direct decode panels usually improve 20–40% with unchanged allocation; whole encode mixed. Focused race across six actual cases and valid width controls pass; compiled producer identity and exact independent replay 84768f9cacb4d8ef8a234f6f43a02544c6ae851c. No native format or bounds change, no cumulative patch.


## Complete independent evidence

The numbered evidence-*.b64 files in this directory are consecutive parts of one base64 stream. Concatenate them in lexical order, decode using a standard base64 decoder, verify SHA-256 bd893d89b94b046da9d2f3b074f7255d1eb0b460d92e6f48773f75e042d4e58b, and unzip. The ZIP holds the exact original per-study files (source/tests, patches, raw receipts and fixture instructions). Use the recorded owner pin. This is not consolidated code.

The standalone native.patch is the same exact original patch as native.patch in the evidence archive.
