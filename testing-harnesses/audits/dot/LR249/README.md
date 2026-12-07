# LR249: standalone dictionaries can survive expiry, but most gains are small

**Completed; no engine patch selected.** Exact libzstd 1.5.7 comparison on pinned curl and nginx release pairs. Train on prior-release samples only and compare raw suffix, same-family trained and independent other-family trained dictionaries in four sizes. Price the entire dictionary object plus anchor metadata, with no required prior archive. Tested 384 cells, 196,608 actual exact 4 KiB checks; capped cases verified every cold-byte bound.

| Hard cold ratio | Smaller including dictionary / 96 | Saving at least 2% | Best saving | Median |
|---|---:|---:|---:|---:|
| 1× | 0 | 0 | 0% | 0% |
| 1.5× | 45 | 6 | 3.41% | 0% |
| 2× | 62 | 18 | 6.92% | 0.54% |
| Uncapped | 68 | 28 | 11.62% | 0.77% |

At 1.5× the best early curl 4 KiB case used the raw 1 KiB prior suffix: modeled total storage 1,042,301→1,006,708 B, cold p95 3,921→4,285 B (1.09×). At 2×, both early 4 KiB cases did best with a trained 2 KiB dictionary: curl 6.92% and nginx 5.36% savings, cold p95 1.23× and 1.35×. A single raw 1 KiB choice evaluated uniformly across the panel wins seven of eight cells at 1.5×, but median saving is 0.65%, and one cell slightly loses. This is not a universal codec win, nor a result for preserving original gzip bytes. Cold bounds price compressed objects, not requests/RTT.

Next test matching the training distribution to file type with all dictionaries and selection bytes priced, rather than increasing the cold allowance. [RocksDB's deployed design notes](https://rocksdb.org/blog/2021/05/31/dictionary-compression.html) found nearby-file samples significantly weaker than same-file samples; the observed other-family weakness here is consistent, but this is not their workload. [RubikFS, FAST '26](https://www.usenix.org/system/files/fast26-huang.pdf) separates similarity and hotness in physical packing; its measured startup trace is not a proxy for random object reads.

Reproduce with PLAN.md. Unpack raw receipts with `base64 -d raw/standalone-dict.jsonl.gz.b64 | gzip -dc > standalone-dict.jsonl`. The exact content hash is in raw/jsonl.sha256.
