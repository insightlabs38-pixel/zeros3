# LR62: exact typed temporary reference spools

**EFFECTIVE for temporary storage.** Across 4,991,885 real native references in 16 binaries, intermediate files dropped from **82.92 to 23.17 MB (−72.1%)**. This is the sum of temporary spool file lengths, not installed object size, device I/O, or peak disk usage. The original logical work cap is unchanged.

| Real temporary file | Fixed | Typed compact |
|---|---:|---:|
| Loop 2.3.2 | 15.87 MB | 4.37 MB |
| Calendar 24 | 11.98 MB | 3.36 MB |
| AntennaPod 3.13.0 | 17.21 MB | 4.94 MB |
| Newtonsoft.Json | 1.67 MB | 0.52 MB |

Delta-only and first compact tags cut bytes but cost CPU in repeated reads. A fast class-zero tag restored DEX pricing, but CLR's class escapes exposed a large regression: Newtonsoft two replays rose 5.85→10.69 ms. The typed buffered form returns that to 6.02 ms; Loop was 52.25→53.81 ms with writes 24.14→20.98 ms. A real, separately framed 128-record block dropped to 19.55 MB but Loop replay rose to 81.27 ms and writer scratch grew. Not promoted.

Eight full primary papers informed the controls. All six integrated variants matched the native tuple tapes on two ordered rewinds, and the independent block prototype matched as well. The clean candidate matched all 96 previously pinned whole wire/reconstruction cases and exact temporary file prices. No altered persistent schema, read authority, or load limits. Internal truncated records remain incomplete, not valid prefixes.

[Papers](PAPERS.md) · [Methods](METHOD.md) · [Reproduce](REPRODUCE.md).

Whole local encode confirmation gave Loop 435→413 ms, AntennaPod 414→392 ms, Calendar 267→269 ms and Newtonsoft 150→158 ms; all timing ranges overlapped. The adoption case is the measured scratch-byte reduction, not a universal speedup.

Focused managed root tests, two race-enabled fidelity suites, standalone vet and the single-file executable build passed.
