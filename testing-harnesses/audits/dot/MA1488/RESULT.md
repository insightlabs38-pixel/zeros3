# MA1488: reuse the compressed prefix already read with a block table

Native signed ranges over three release-derived objects and a repetitive positive control, with actual blocked DEFLATE and cold LZRC packs. Three rotated brackets for stock, reuse any overlap, and reuse at least 512 bytes. All 17,280 signed responses matched exact bytes. Measured ReaderAt counts and returned bytes for the local blocked header/payload path only; dictionary and unrelated reads were not included. No device I/O claim.

| Natural-object lane | DEFLATE bytes, stock→any reuse | LZRC bytes, stock→any reuse |
|---|---:|---:|
| Start 4 KiB | 4.52→4.27 MB (−5.4%) | 2.95→2.70 MB (−8.3%) |
| Uniform 4 KiB | 3.15→3.04 MB (−3.3%) | 2.67→2.54 MB (−4.9%) |
| Uniform 64 KiB | 5.43→5.27 MB (−2.9%) | 4.75→4.53 MB (−4.6%) |

Natural tapes saved **no ReaderAt calls**. The repetitive positive control kept correct bytes with 480→240 calls in both codecs at the any-overlap threshold, but the 512-byte threshold removed that benefit. Timing was noisy, including large wide-range outliers with opportunistic reuse; it does not establish that the copy trades favorably against the current read. No patch for default use. Keep the harness to compare in a high-latency/backend environment if that path is relevant, or test a smaller first-read window separately.

Reproduce with this test-only diff, the Go test and the [LR508 fixtures](../LR508/RESULT.md) at DF71/72. This path leaves the current block, table and full-digest validations intact.
