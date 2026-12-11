# MA1670 | Allocation rejects packed-manifest read windows for LIST

Warm signed listings, real sealed pack manifests, stock vs. reusing the engine's fully verified window path with 8 KiB / 32 KiB windows. Hash/header checks, decoding, and fallback remain, and all 3,024 complete signed XML receipts match.

For 1,000 entries, 8 KiB and 32 KiB read 56 and 16 windows, respectively (about 459 and 485 KiB total window reads), and hit 944 and 984 records. But cumulative allocated bytes/request were 1.14 MB stock vs. 1.62 / 1.66 MB, over 40% higher; median wall was 1.47 ms stock vs. 1.59 / 1.48 ms. Similar allocation penalty on the 512-entry prefix case. Bytes here are file reads, not cold device traffic. Hold; favor the cheaper scratch experiment for signed LIST.
