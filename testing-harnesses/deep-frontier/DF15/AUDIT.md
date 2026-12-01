# DF15 incumbent audit

| Mechanism | Where | What it already does |
| --- | --- | --- |
| CDC v1 | `findCDCBoundary`, `cdcScan`, `cdcChunker` | Frozen gear CDC, 16/64/256 KiB min/target/max. On MDN the actual mean chunk is 218 KiB, on M4 tar 115 KiB, BusyBox 100 KiB. |
| Record codec | `packCompressor.encode*`, `packPriceLen` | Independent DEFLATE level 6 per record, raw unless 1/16 smaller. 44 B record header plus 52 B index entry. |
| Pack context | `encodeBlocked`, `stagePackDict`, `trainPackDict`, `choosePackPreset` | Opt-in blocked records primed with a 32 KiB trained pack dictionary; preset context for records up to 4 KiB. |
| Native delta | `xdEncode`, `xdEncodeOpsSum`, `rgGraph.deltaOpt` | COPY/ADD program against up to four bases, cut into frames of `FrameSpan` (default 128 KiB) target bytes, each frame program deflated alone. Literals never see copied bytes. |
| Delta reader | `authDeltaBody.ReadAt` | Locates one frame, reads and inflates its whole program, executes only ops overlapping the range. |
| Region planning | `rgGraph.cdcOpt`, `memOpts`, `windowedOpts` | Heterogeneous delta, representation and CDC options priced by projected pack bytes and read model. |
| Concat/leaves | `repKindConcat`, DF12 compiler | Arbitrary stored-leaf segmentations with proof, placement, GC and the DF12 opt-in subtree reader. |
| DF14 locator | ordinal generation | Not part of these comparisons: all lanes use the canonical no-sidecar open. |

The DEFLATE window is 32 KiB. Any record split loses at most the history
inside that window, so context loss is local; framing and Huffman tables
are per stream. Every independent stream boundary is therefore priced by
what the next 32 KiB can no longer reference.

## Decomposition (first version of each family, payload bytes)

| Family, CDC target | Fragments | One stream | Fragments with history | Independent records | Groups of 16 | Pack dict emulation |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| MDN 64 KiB (native) | 60 | 699,555 | 700,425 | 728,717 | 701,794 | 776,994 |
| MDN 16 KiB | 273 | 699,555 | 703,525 | 827,111 | 708,475 | 1,012,875 |
| MDN 4 KiB | 1,272 | 699,555 | 733,810 | 1,242,842 | 739,286 | 1,668,275 |
| MDN 1 KiB | 17,778 | 699,555 | 887,148 | 5,344,841 | 1,184,863 | 2,441,533 |
| M4 tar 64 KiB (native) | 85 | 2,032,776 | 2,033,353 | 2,095,148 | 2,037,532 | 2,155,410 |
| M4 tar 1 KiB | 7,109 | 2,032,776 | 2,219,273 | 3,634,662 | 2,334,432 | 3,197,029 |
| BusyBox 64 KiB (native) | 20 | 1,058,786 | 1,058,209 | 1,067,938 | 1,056,384 | 1,082,637 |
| BusyBox 1 KiB | 1,682 | 1,058,786 | 1,128,688 | 1,325,106 | 1,111,603 | 1,313,057 |
| M4 gzip 1 KiB | 1,955 | 2,006,800 | 2,003,462 | 2,006,643 | 2,006,643 | 2,109,221 |

All scales are in `raw/decomposition.log.gz`.

With full history, 1 KiB MDN fragments cost only 27% more than one
stream; independently they cost 664% more. Window loss, not framing,
dominates. The emulated pack dictionary recovers part of it at small
scales but costs more than it saves at native scale.

## Reuse is finer than any economic record

Native XD between consecutive MDN versions uses 204,910 and 158,050 ops;
copies average about 115 B. Only half of the copied bytes lie in copies of
at least 512 B, almost none in copies of at least 4 KiB. M4 tar copies
average about 140 B. Even with ideal history context, 1 KiB CDC
deduplication keeps 2,508,247 B of MDN payload, against 1,602,049 B for
the XD chain on a native CDC base. A stored record shared k times pays
h + k·r + C_ind(R) to save Σ C_ctx(R) of in-stream cost (h = 96 B record
header and index, r = 36 B root member). With MDN's in-stream ratio near
18.7, a three-times shared record breaks even only above about 1.9 KiB
before its own compression loss.
