# MA541: select the namespace comparison on the qualified MA524 overlay

Branch-only audit overlay. Apply the unchanged [MA534 patch](../MA534/ma534-prefix-point-lookup.patch) to prior source f9bb8cb7832438ef2e2af13db9ee6b9060198ab9104b54b7d467186e1fdd73da. Pre-regeneration SHA-256 a94b72a85684aa0e163fffca27304569f8f290ddcbd3fe957431e88ca91428c9; final **0b92e2651bba501ebe96fdd5de07935b0b03ed7a64c6c63e970d5ccfe1d4d5e0**. Standalone bf6c5f11c6885aaaca37b33fbfcbf977f4f8398ba575dfee6304c454f265bcad. Existing namespace wire, validated sorting, payload alias ownership, restart search and iteration stay intact.

- [Long warm controls](WARM.md): **14,155,776 exact points**, two aliases and three real source-name sets. Warm mixed curl −32.0%, nginx −36.1%, Lua −23.8% direct CPU. No claim of media-cold or signed S3 performance.
- Signed namespace correctness: 432 HEAD and 18 LIST; exact ordering, HEAD metadata and expected misses.
- Independent [signed body evidence](raw/signed-parquet.log) on this build: **490 requests** (480 partial 1/4/64 KiB GETs, five HEAD, five whole GETs), five authentic plain/Zstd/Snappy files. Range bytes, ETag, Content-Range and complete bodies match; 480 native range source closes and no fallback counter increment. Loopback only.
- 17 unchanged producer witnesses, Unicode and lifecycle tests, focused race **28.550 s**, vet and one-file build pass. Race uses the stated shorter namespace repetitions only. The compact-layout, replay-queue and readahead candidates are not in this hash.
