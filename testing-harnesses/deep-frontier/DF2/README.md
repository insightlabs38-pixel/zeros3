# DF2. Compression efficiency of exact compressed-domain translation

Starting commit `618ccd09586ec3bb04dae042a73bb09603576b21`. The first admission policy and read mix were frozen at `bcc03193b061972f3924f65ed17700c304563f22` before opening zlib and GNU Make. A compatibility revision was frozen at `9360a189a7805ec624b638d508dc375ad622791d` before opening cmark. See the [compatibility checkpoint](COMPATIBILITY.md) for the preserved refusal and revised eligibility. See [preregistration](PREREGISTRATION.md), [frozen policy](CONFIRMATION.md), [intermediate findings](CHECKPOINT.md) and [reproduction](REPRODUCE.md).

## Why the adjacent advantage disappears

An adjacent GF7 target keeps the original compressed CDC records of its source. Publishing a reconstruction for that source does not replace those records in later targets' closures. For the four curl releases with all names retained, the live source union alone contains 12,430,900 B in packed payload. The 4,133,099 B oldest upload remains ordinary CDC and two additional original representations account for 8,297,801 B. The source union exceeds the entire 6,463,488 B archive store even if the incumbent's target instructions cost zero. This bound applies to direct references to the measured, mostly unique compressed source records. A fixed anchor replaces that growing union with one retained basis and a sequence of target-specific programs.

| curl visible versions | CDC | Archive | Adjacent GF2 | Adjacent GF7 | Periodic GF7 | Oldest GF7 | Oldest with relative corrections |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 1 | 4,169,728 | 4,169,728 | — | 4,169,728 | 4,169,728 | 4,169,728 | 4,169,728 |
| 2 | 8,306,688 | 5,267,456 | 6,217,728 | 4,616,192 | 4,616,192 | 4,616,192 | 4,542,464 |
| 3 | 12,484,608 | 5,988,352 | 14,315,520 | 10,342,400 | 6,254,592 | 6,254,592 | 5,910,528 |
| 4 | 16,662,528 | 6,463,488 | 21,807,104 | 15,175,680 | 11,087,872 | 7,991,296 | 7,360,512 |

The successive marginal physical costs for the relative oldest policy were 372,736 B, 1,368,064 B and 1,449,984 B. Adjacent GF7 paid 446,464 B, 5,726,208 B and 4,833,280 B. Archive paid 1,097,728 B, 720,896 B and 475,136 B. Native source sharing removes the intermediate originals, but the release transition from 8.10 to 8.11 makes the remaining oldest-anchor instructions costlier. With dense instructions, GF7's program payload grew from 2,428,101 B adjacent to 3,557,836 B oldest. Relative corrections reduced the latter to 2,936,066 B without adding a basis or changing target bits.

The compact-span variant copied only source byte intervals actually addressed by each program, merging gaps of at most 64 B. It rewrote absolute offsets while preserving every bit phase and used existing verification and pack layers. The second and third curl bases still covered 3.63 and 3.95 MB before merging. The complete store allocated 14,737,408 B. Compacting a late anchor was useful in isolation and insufficient to avoid the cost of retaining it. Lua's pair also shows why whole-store accounting matters. Relative correction reduced priced packet payload, but separate loose allocations made the new pair 540,672 B against 512,000 B for adjacent GF7.

## What the target needs to express

The TypeScript 1→2 control reproduced 334,390 corrections. Its DEFLATE output was 33,854,229 bits across 145 translated frames. The dense logical program separated into 138,539 B in run headers, 437,118 B in literal tokens, and 2,676,264 B in correction varints. The target header descriptions occupied 12,771 B before index compression, and the packet-only index was 63,841 B including tables, frame checksums, references and gzip envelope. No frame used raw fallback. The curl oldest plans used two raw frames per target and carried 110–113 KB of masked compressed bytes for those frames.

A finite conditional bound separates coding from expressiveness. Fix the basis, run positions and boundaries, decoded lengths, target Huffman tables and correction count. For each eligible token position, let its set contain the legal alternative distances under the output table and the available window. To cover all independent assignments with that count, a uniquely decodable packet needs a worst-case codeword of at least the log₂ of the sum, over eligible position sets of that size, of the product of their alternative counts, up to one bit for variable-length codewords with separate framing. The expression contracts when actual content constrains those choices. It neither assigns full entropy to every nonzero correction nor proves a minimum size for this particular gzip. Raw retained spans have a related counting bound only when arbitrary bit patterns are admissible. The exact union of source intervals is the byte-granular access requirement for the measured direct plans before copying short gaps.

The relative packet represents changes in the numerical LZ distance rather than high-bit XORs between packed token words. It records a sparse gap and predicts each nonzero distance delta from the preceding nonzero delta within the run. Native decode uses bounded canonical varints, checks distances against the original DEFLATE range, emits under the target Huffman tables, and checks the exact frame digest. Dense and raw fallbacks remain available. The recipe capability is versioned, feature-fenced on disk and in native transfer, and does not change the normal optimizer or production defaults.

On the TypeScript pair, packet-only native pack file size went from 1,447,331 B dense to 1,061,948 B relative. Sparse XOR and XOR prediction saved less. Full physical allocation went from 5,681,152 B to 5,292,032 B. Archive remained smaller at 5,177,344 B. At one client the TypeScript warm median whole took 136 ms for relative DF2 and 1,101 ms for archive, while 4 KiB and 64 KiB medians were 2.29 and 5.31 ms against archive's 15.82 and 54.33 ms. Dense GF7 whole took 143 ms, and its two short ranges were 1.91 and 5.06 ms.

## Competing mechanisms

- Exact-only distance matching used materially more space on both development histories. It lost corrected token runs despite writing zero correction events. The TypeScript packet pack rose to 3,322,794 B. A local hybrid that verified raw or shifted copy spans through the GF2 decoder helped nine frames of curl's first pair and saved under one 4 KiB allocation unit. It selected no spans on the TypeScript pair and the later curl targets.
- Shared predecessor program dictionaries tested adjacent block positions and two sketch-selected moved candidates. The residual carried a predecessor digest and output sizing. Independent replay validated the residual. A closure-aware admission rule shared only when the original dictionary was still independently retained. For the oldest curl history, its full staged program pack declined from 3,770,952 to 3,698,356 B. Selecting solely on incremental packet size and pinning required original dictionaries increased the same pack to 4,693,765 B. After pruning, a shared packet must still fetch and verify its dictionary or materialize itself. The closure-aware saving is too small to warrant that extra access and retention path. The change was priced in a native pack prototype, separate from signed results.
- Composing adjacent reconstruction eliminated independent intermediate anchors. It priced the four-version curl closure at 6,782,976 B of native pack allocation before store metadata. For a deterministic 4 KiB range, a lazy DFS-style request replay took about 273–285 ms. Caching verified frames within the request reduced it to 178–196 ms and still replayed 151 frames across the dependency chain. Eager reconstruction read both whole ancestors. Its 4 KiB sample remained above 230 ms. These are standalone, exact pack-backed results. The direct native oldest plan took around 2.5 ms for the 4 KiB class. Repeated frame work explains only part of the composition penalty.
- The controls include direct Zstandard 1.5.7 compressed-byte patches and native XD patches against the first release, both independently applied and checked bytewise. At four curl versions they priced 16,474,112 and 16,371,712 B in standalone packs. The GF2 Preflate-style witness retained the canonical inflated streams, native CDC boundaries and a complete checked reconstruction witness. Its four-version closure priced 35,917,824 B. This control is the repo's witness implementation with direct canonical CDC. B9/B10's archive lane supplies the stronger canonicalization baseline with tar-aware sharing. Those witness costs describe the in-repository implementation.

Arithmetic deltas, sparse event coding, preset dictionaries, and exact DEFLATE reconstruction are established techniques. The contribution tested here is their use in independent, verified compressed-output frames with native retained-history accounting. Physical pack placement belongs to DF3. [RFC 1951](https://www.rfc-editor.org/rfc/rfc1951) · [RFC 1952](https://www.rfc-editor.org/rfc/rfc1952) · [Preflate](https://github.com/deus-libri/preflate) · [Zstandard](https://github.com/facebook/zstd)


## Independent histories and retention

All sizes in these tables are allocated bytes after native finalization. See the [original confirmation](results/confirmation-frozen.jsonl), [compatibility confirmation](results/compatibility-confirmation.jsonl) and [reversed trials](results/confirmation-reverse.jsonl). The first GNU Make run used the original frozen compiler. cmark was opened after the compatibility revision was frozen. The zlib rerun is a compatibility diagnostic; its initial refusal remains part of the evidence. Both independent panels used exact compressed bytes from their pinned releases or tags.

| Family and prefix | Direct CDC | Archive | Adjacent GF7 | Oldest GF7 | Relative oldest |
| --- | ---: | ---: | ---: | ---: | ---: |
| GNU Make, 2 | 4,329,472 | 3,215,360 | 4,169,728 | 4,169,728 | 4,100,096 |
| GNU Make, 3 | 6,643,712 | 4,009,984 | 8,720,384 | 6,467,584 | 6,377,472 |
| GNU Make, 4 | 8,998,912 | 4,468,736 | 12,304,384 | 8,814,592 | 8,712,192 |
| cmark, 2 | 520,192 | 339,968 | 344,064 | 344,064 | 368,640 |
| cmark, 3 | 774,144 | 368,640 | 679,936 | 462,848 | 438,272 |
| cmark, 4 | 1,040,384 | 446,464 | 1,048,576 | 643,072 | 606,208 |
| zlib diagnostic, 2 | 3,022,848 | 1,970,176 | 2,383,872 | 2,383,872 | 2,084,864 |
| zlib diagnostic, 3 | 4,521,984 | 2,129,920 | 4,714,496 | 3,305,472 | 2,719,744 |
| zlib diagnostic, 4 | 6,037,504 | 2,306,048 | 7,340,032 | 4,534,272 | 3,354,624 |

The relative oldest policy's marginal bytes from releases 2 to 4 were 2,093,056 / 2,277,376 / 2,334,720 for GNU Make, 94,208 / 69,632 / 167,936 for cmark, and 565,248 / 634,880 / 634,880 for zlib. These increments start from one ordinary CDC object. For Make, releases beyond the first pair each saved little over direct CDC after the oldest compressed data stopped being a good approximation. Its 6,610,857 B of packed target programs dominated the final candidate. For curl, even eliminating all 195,839 B of recipe payload, with normal pack rounding, would leave most of the 897,024 B gap to archive. Large release changes and target-specific streams are now the limiting mechanisms in these histories.

cmark's first pair illustrates an avoidable physical effect. The dense target's seven programs occupied 57,632 B of packed payload. Relative admission reduced the logical target programs from 183,113 to 63,386 B, but those seven records stayed loose and charged 81,920 B of allocated blocks. The recipe charged another 8,192 B loose. Complete allocation increased 24,576 B. Once the four-version closure was packed, the relative policy saved 36,864 B against dense oldest GF7 and 442,368 B against adjacent GF7.

| Four releases | Lane | Visible | Snapshot | Older names pruned, snapshot held | Snapshot removed and GC |
| --- | --- | ---: | ---: | ---: | ---: |
| GNU Make | Archive | 4,468,736 | 4,464,640 | 4,464,640 | 4,141,056 |
| GNU Make | Adjacent GF7 | 12,304,384 | 12,296,192 | 12,296,192 | 3,616,768 |
| GNU Make | Relative oldest | 8,712,192 | 8,695,808 | 8,695,808 | 4,337,664 |
| cmark | Archive | 446,464 | 446,464 | 446,464 | 413,696 |
| cmark | Adjacent GF7 | 1,048,576 | 1,052,672 | 1,052,672 | 397,312 |
| cmark | Relative oldest | 606,208 | 606,208 | 606,208 | 446,464 |
| zlib diagnostic | Archive | 2,306,048 | 2,301,952 | 2,301,952 | 1,949,696 |
| zlib diagnostic | Adjacent GF7 | 7,340,032 | 7,331,840 | 7,331,840 | 2,654,208 |
| zlib diagnostic | Relative oldest | 3,354,624 | 3,354,624 | 3,354,624 | 2,158,592 |

Snapshot retention preserved all older closure bytes after pruning. Dropping the snapshot recovered unrelated programs; the last target still needed its source. Fixed oldest can retain a larger one-target closure than adjacent after pruning, as in Make and cmark. With a single surviving version, ordinary CDC allocated 2,379,776 B for Make, 290,816 B for cmark, and 1,544,192 B for zlib, all below their translated survivor closures.

## Signed read costs

Median warm latency in milliseconds for the newest of four releases. These are single-client signed exact reads using the optimized DF1 path and ordinary scheduler with DF2-SATURATION request coalescing disabled. Runtime and disk counters, every sample, staged writes, and cold or mixed control receipts are in `results/`.

| Family | Lane | Whole | 4 KiB | 64 KiB | CPU ms per 24-request mix |
| --- | --- | ---: | ---: | ---: | ---: |
| GNU Make | CDC | 2.87 | 0.14 | 0.18 | 41 |
| GNU Make | Archive | 733.08 | 35.07 | 58.02 | 12,121 |
| GNU Make | Adjacent GF7 | 81.16 | 2.95 | 4.56 | 791 |
| GNU Make | Relative oldest | 22.43 | 0.39 | 0.59 | 240 |
| cmark | CDC | 0.30 | 0.11 | 0.12 | 7 |
| cmark | Archive | 155.52 | 26.43 | 50.65 | 2,145 |
| cmark | Adjacent GF7 | 9.36 | 2.17 | 4.36 | 146 |
| cmark | Relative oldest | 9.38 | 2.35 | 4.64 | 154 |
| zlib diagnostic | CDC | 1.14 | 0.16 | 0.19 | 29 |
| zlib diagnostic | Archive | 237.93 | 5.23 | 22.84 | 3,045 |
| zlib diagnostic | Adjacent GF7 | 35.05 | 1.16 | 3.33 | 362 |
| zlib diagnostic | Relative oldest | 30.15 | 1.01 | 3.33 | 336 |

The allocated bytes per mix declined from 3,634 to 191 MB against archive for Make, 347 to 59 MB for cmark, and 512 to 168 MB for zlib. The candidate's 4 KiB cold page-eviction probes took 5.92, 3.59 and 3.91 ms in the same order, against archive's 57.50, 39.97 and 19.59 ms. These single cold probes validate the access path and do not estimate cold tails. A short signed namespace probe and the mixed maintenance run provide separate service observations. Use the read samples for variability and small medians, with no tail-frequency claim from these window sizes.

The four-release stores staged 25.93 MB of process disk writes for relative Make, 2.17 MB for cmark and 11.92 MB for zlib, from ingest through repack, against archive's 131.31, 19.88 and 66.89 MB. Archive remained the physical allocation leader in these four-release confirmation stores. For Make, the relative compiler used 1.75 CPU seconds to ingest and finalize versus 24.52 in archive. The span-rescue path increases compiler work when large candidates require another token pass. On zlib it used 2.16 CPU seconds versus 1.03 for dense oldest GF7.

The reversed native trials used independently downloaded and checksum-verified release files. All 48 allocation cells reproduced exactly across pair and four-release states for archive and the relative finalist. At four releases, relative whole medians were 21.5–22.4 ms for Make, 9.31–9.38 ms for cmark, and 29.6–30.2 ms for zlib. Archive medians over the same two runs were 733.1–733.3 ms, 155.5–156.3 ms, and 231.4–237.9 ms. The cmark 4 KiB and 64 KiB comparisons against dense GF7 are close enough that the principal gain there is space.

## Decision

Retain the versioned arithmetic decoder as an opt-in research capability. The four-release cmark and GNU Make histories add independent points with lower allocation than adjacent GF7 and much faster signed access than archive. The cmark pair's loose-allocation regression, the larger archive advantage on Make and zlib, and the single-survivor retention costs rule out unconditional promotion. The data separate the avoidable intermediate-source accumulation from a larger genuine cost of expressing cross-release drift. Dialing down correction bytes alone leaves both the poor oldest-basis approximation and retention-dependent costs. Relative oldest was 1.3% smaller than archive over the first three curl releases. At four releases the sign reversed. On the TypeScript pair it used 2.2% more allocation than archive with an approximately 8× faster median whole read.

The large-frame compatibility repair uses the existing bounds. Incumbent dense publication splits oversized raw fallback bytes into exact, checksummed frames. Relative mode can admit a sufficiently compact program for the complete original block. Corrupt or missing frame records, unusual headers, valid bit phases, transfer negotiation, rollback, pack relocation, signed peer repair and the capped large-frame paths were exercised on disposable stores. The native replay protocol is versioned as `deflate-translate-relative-v1` and published through the research harness. The ordinary optimizer and signed replay defaults retain their existing behavior.

The focused race suite, three parser fuzz targets and production build passed. [Qualification result](results/verification.txt)
