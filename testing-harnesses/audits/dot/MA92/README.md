# MA92 physical Parquet page assembly | EFFECTIVE

Closed DF41 source 0b19341d42fc7d41d35b5f1b88e9794040a7d427 (zeros3.go SHA256 7b464621801bde48a875cbedd8e56d2fe360dfdb2b0c08487fbe05968cc70187), lines 128423–128927. Also read immediate analyzer/cursor calls and the typed hybrid helper. No change to stored bytes, stream class, replay proof, or production branches.

| Physical producer page | Baseline → patch local median | Allocation |
|---|---:|---:|
| Float32 BYTE_STREAM_SPLIT decode | 205.9 → 108.8 µs | 225,872 → 152,144 B |
| Float64 BYTE_STREAM_SPLIT decode | 121.6 → 68.7 µs | 149,336 → 108,376 B |
| Fixed-width INT32 dictionary decode | 359.1 → 195.3 µs | 569,032 → 185,296 B |
| Variable-width string dictionary decode | 1,034 → 900 µs | 3,442,864 → 2,855,864 B |
| Native Snappy RLE boolean encode | 239.1 → 174.6 µs | 183,800 → 19,952 B |
| Native LZ4 PLAIN string decode | 40.6 → 27.5 µs | 110,800 → 33,488 B |

- Byte-stream transpose specializes width 4/8 and leaves all other byte widths on the original exact traversal. Boolean expansion/packing operates eight records at once and still treats any nonzero input record as true. Narrow hybrid arrays remove the extra uint32 conversion for verified bounded definition streams and RLE booleans; explicit run/padding values and all dictionary indices keep full widths. Definition encoding and standard boolean encoding push existing predictor values directly.
- Fixed dictionary expansion reserves exact size only when it fits the existing page budget, retaining ordered checks and duplicate dictionary semantics. Variable dictionary and PLAIN record-end reservations are bounded; for PLAIN, reserve only once 32 length records have passed. Dictionaries do not reorder values or mask differences.
- Whole-file local allocation fell 58.16→46.90 MB on uncompressed BSS, 193.14→181.85 MB on Snappy BSS, 126.48→108.69 MB on Snappy dictionary, and 141.08→130.72 MB on LZ4 PLAIN. Median whole-run ratios .875 / 1.201 / .662 / .672 in the first three-pair sample. Isolated six-pair Snappy BSS rerun .949, with slow outliers in both variants: no clean speed claim for this lane. Odd-width fixed31 decode was 1.144× locally despite reduced allocations; transpose is unchanged there. Timing is lab-only.
- Independent upstream [Apache Parquet ALP fixture](https://github.com/apache/parquet-testing/blob/09f3cdbde45302f0f0c689c950e465e98a9df960/data/alp_extended.zstd.parquet): all 30 actual Enc=10 data pages remain opaque; the diagnostic now calls the encoding ALP. Four cut modes matched recipe hash and member order, 28 exact range reads. No native ALP value decoder.
- Seven generated-but-native Arrow files cover 504 actual saved page/level streams (325 BSS), four unsupported DELTA_BINARY_PACKED pages, 28 full native round trips with 168 range checks, and 16 signed checks after reopening/deep verification across four objects. Additional independent bit/boolean tests, race, focused fuzz, vet and single-file build. Full root suite not run.
- Patch reconstruction and hashes in PATCH.md; recipes/tests in REPRODUCE.md. No optional format. Next audit the Parquet structural recipe marshal/parse region at DF41 128929.
