# LR54: exact float blocks | EFFECTIVE in decimal lanes, not a format change

Scope: faithful standalone prototype for the physical-value path near Parquet page records. The upstream branch closed DF41 at 0b19341d42fc7d41d35b5f1b88e9794040a7d427; its actual zeros3.go SHA256 is 7b464621801bde48a875cbedd8e56d2fe360dfdb2b0c08487fbe05968cc70187. No engine modification or recommendation to replace the original Parquet/S3 byte representation.

## Results

Stored bytes at 16 KiB original block geometry, including checksums, tags and offset directory. Strong comparator = smallest of four block-local Zstd variants per input, not just plain DEFLATE.

| Data | Strong comparator | Exact FoR | Route residual | Best supported conclusion |
|---|---:|---:|---:|---|
| NYC Yellow 2024 (five native F64 columns) | 1,178,020 | 987,374 | 880,860 | Route saves 25.2%; direct FoR saves 16.2% |
| NYC Green 2025 (five native F64 columns) | 431,725 | 340,903 | 314,242 | Route saves 27.2%; direct FoR saves 21.0% |
| NOAA three columns (derived decimal units) | 207,456 | 166,788 | 132,982 | Route saves 35.9%; this is not a native floating file |
| Isabel dense pressure, temperature, wind (six native F32 slices) | 4,250,387 | 5,336,054 | 4,984,197 | Neither decimal mode wins; even the best Go mode per file is larger |
| Isabel near-zero cloud (two F32 slices) | 6,302 | 5,576 | 8,335 | Direct FoR wins here; one slice is entirely zero, the other has only 388 nonzero words |
| F32 Safetensors (twelve tensors) | 317,525 | 435,350 | 378,712 | Strong fallback necessary; sampled Go selector chose raw on every frame |

- Go oracle adaptive result is an upper bound: Yellow 859,851 B, Green 304,047 B. The cheap sample selector uses 893,680 B and 319,075 B respectively. It selects raw on the model, where strong Zstd still wins 11.3%; don't deploy it as a universal selector. For Yellow trip distance, the direct route stored 206,168 B vs 370,369 B plain DEFLATE; identical reopened file ranges fetched 714,174 vs 1,285,167 bytes (222 reads each). Local resident p50 in that range run 16.6 vs 79.5 µs, not cloud latency.
- Direct FoR supports actual point extraction after verifying a block. Route compression saves bytes on sparse tolls (Yellow 115,632 → 22,277 B compared with single-scale FoR) but requires a whole-frame decode. Fixed-lag XOR and exact run encoding were not strong enough to replace BSS/XOR+Zstd on dense scientific values.
- The checked bounded 64-bit extraction changed no encoded size or mode across 870 common experimental cells. The referenced bit-loop remains reconstructable from the saved diff.
- Coverage: 35 immutable/derived/control streams, 1,050 measured Go cells and 420 Zstd cells, original versus reconstructed bytes and direct-point cross-checks; 135 separately reopened files and 26,595 exact byte ranges. Race, vet, build and short fuzz passed (15,204 executions, then progress counter plateaued). No whole-store claims.
- Seven full browser PDF exports, including 2026 VIREL, DeXOR and Dolphin, plus the current Apache standardization article. [Sources](SOURCES.md), [methods](METHOD.md), [commands](REPRODUCE.md), raw evidence and all prototype source included.

Handoff: first detect existing Enc=10 Parquet producer pages and make **opaque page fallback/replay** exact; never translate this custom decimal division framing into the official Parquet encoding. Further research: optimize writer scale admission with a budget, separately test split exponent/significand on dense F32 and a point-aware lane tag index, then require original full-object byte identity and measured storage wins against the appropriate native compressor. No production default or standalone format proposed.
