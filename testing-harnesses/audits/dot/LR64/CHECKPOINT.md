# LR64 working checkpoint

- Both fuzz-zero source application orders match the same closed DF42+MA111 source; all 138 ordered native wire cells unchanged.
- Four full PDFs exported in the cloud browser plus Chromium Zucchini and RFC 3284 documents. Two independent downloads succeeded in the benchmark computer; direct downloads for two other PDFs timed out there. Browser full exports succeeded for all four.
- 75 real existing-version envelopes: five pairs × three spans × five modes, exact target whole and 257 4 KiB ranges each for stock uncompiled and DF42 compiled programs. Neither masked basis bytes nor target inverse is present on the read path.
- Held-out Newtonsoft 64 KiB: stock 147,967 B, raw fixed 148,356 B, best-frame mask/raw 115,322 B. Another held-out Immutable patch remains ~4 KB with no gain; larger Immutable crossing version major 71,323 to 58,639 B at 64 KiB. Read fragmentation (e.g. Newtonsoft p95 compiled read calls 5→9) is a real tradeoff. Five-process warm/cold price and fresh System.Text.Json/DependencyInjection validation next.
