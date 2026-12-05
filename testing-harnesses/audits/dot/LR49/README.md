# LR49 PARTIAL: Evidence-driven exact LZ4 search

Pin: closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b. Eight full recent papers and the reference block format were read; SOURCES.md separates transfers, alternative representations, and inaccessible articles.

| Intervention | Verified result |
|---|---|
| Last possible seed for the known target match | 17,319 paired predictions: 7,995 fit and 9,324 held out, all longest exact prefixes unchanged. Fit candidates visited 1,465,469 → 1,301,600 positions; held out 1,887,231 → 1,680,762. This is search-loop work, not whole-system CPU. |
| Reject incompatible literal count/offset before extending | Held-out match-length calls fell 482,005 → 474,445 with both gates. Small CPU effect alone; always retained with the exact candidate comparison. |
| Reuse verified prefix rather than building a second array | Combined fast sweep on a 64 KiB TypeScript fixture: ~604 KB/89 allocations → zero in the measured loop; median 352 → 128 µs. Held-out Go parser sweep ~46.9 KB/84 allocations → essentially zero. The input and any unrequested suffix are unchanged. |
| Does it carry to full native selection? | All 485 stock recipe digests and exact archive blocks matched. Held-out SQLite selector from the specialized build 21.6 → 14.0 µs and ~8.7 → 1.1 KB allocated in a two-repeat screen. The ~286 KB map-data HC case remained mixed; its remaining costs are not the same as fast search. No new bytes are stored. |

### Proof obligation and ordinary replay

A found four-byte seed remains part of the match after backward catch-up. Its last allowed physical position is the expected end minus four, not the emitted start. The deliberately over-narrow start-only mutation broke 242 of 3,397 controls, including a constructed one-byte catch-up. The length, literal count and distance still must all match, and the production final byte comparator is unchanged. Prefix reads reuse only already verified target tuples and the terminal tuple is checked without appending into the caller's backing array.

The unspecialized combined trial introduced checks into normal no-target replay. The selected prototype uses two Go compiler shapes from one code body to omit the search-only checks there. Isolated normal-path timing remained mixed and should not be advertised as a universal speedup. The test and patch preserve exact native archive decisions rather than making LZ4 a different compressor.

Final checks: all 675 unconstrained producer digests also matched. Disassembly of the pinned compiler shows the bound comparison/branch in the search shape but not in the replay shape. Eight signed whole/range reads across real Parquet and SST objects passed after archive admission, GC, repack, compaction and reopening, including the race build. Vet, standalone build and clean patch reconstruction passed.
