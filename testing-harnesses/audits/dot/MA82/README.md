# MA82 EFFECTIVE: LZ4 frame memory and exact block reconstruction

Pin: closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b. Contiguous scope 118534–120288, ending before linked predictors. Scope includes the Brotli recipe boundary and LZ4HC independent code; the selected patch retains the HC decisions themselves.

| Finding | Evidence and disposition |
|---|---|
| Frame analysis retained a second copy of the decoded body | Use a frame-relative view of bytes already in the output buffer, including linked frames where the predictor needs a frame-local prefix. On the 3.07 MB TypeScript independent 64 KiB framing, allocated work was 127.08 → 110.95 MB. Linked 64 KiB analysis was 106.11 → 78.00 MB with the combined patch. The complete returned body is still retained as required. |
| Independent replay retained full content for an optional trailing checksum | Stream exact XXH32, retain no duplicate prior independent payload, and reuse one descriptor-bounded block buffer. Independent 64 KiB frame replay allocated 48.47 → 29.30 MB. Twelve isolated replays allocated 581.5–581.6 → 351.5–352.4 MB; process peaks were 44,428–47,828 → 34,380–37,516 KiB. Linked replay still retains predictor history and is not claimed to share that reduction. |
| Decode copied up to 65,535 historical bytes even if a match referenced only part of them | Copy only the referenced prefix from history, expand long forward overlap in bulk, and use bounded prior-block size as an output capacity hint on unknown-length linked input. Real linked TypeScript block: 847,848 → 585,704 allocated B and 20 → 18 allocations. Early untuned variant hit 38 allocations and was replaced. Independent control had the same allocation and similar observed time. |
| Reconstruction verified self-overlap one byte at a time | Compare exact source and target slices across the history boundary. A 1 MiB repeating match stress control rebuilt in 1.56 ms → 0.066 ms; the genuine linked block improved from 72 → 59 µs. That stress gain is not a broad object workload claim. |

**Qualification.** Thirty-five equal frame/recipe receipts including mixed concatenation, empty/stored/compressed and checksum flags; 154 exact blocks, including 77 linked, plus 154 wrong-match controls. The fragmented XXH32 oracle passed 390 size/seed/split cases. Fifteen long/history-window edge fixtures and four short-reader cases passed. Eight signed Parquet/SST whole/range reads passed after native admission, GC, repack, compact and reopen. Native pinned codecs, four race tests, standalone build/Go vet and clean patch reconstruction passed.

Allocator and process memory are not storage bytes or physical pack I/O. Frame and archive recipes remained byte-identical. Some linked timing measurements varied, so no universal CPU claim is made.
