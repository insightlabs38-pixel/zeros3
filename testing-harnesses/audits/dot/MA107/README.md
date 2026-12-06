# MA107: bounded cached scans for DEX strings

**EFFECTIVE for native structural walking.** A one-byte-at-a-time string terminator search was more expensive than the integer work that first drew attention here. The preferred patch searches only resident bytes, up to their original section/size/inclusive string-length cap, and keeps the exact original source refill and error behavior.

| Native release DEX | Walker baseline median | Cached scan median | Whole local decode baseline→candidate |
|---|---:|---:|---:|
| Loop main | 41.34 ms | 28.76 ms | 244.18→188.38 ms |
| AntennaPod 3.13.0 | 32.95 ms | 24.14 ms | 219.54→208.62 ms |
| Calendar 24 | 21.83 ms | 17.04 ms | 115.31→112.65 ms |
| Small KISS secondary | 1.21 ms | 0.91 ms | 7.70→8.53 ms |

Five alternating fresh-process confirmations. Allocation was unchanged. Whole encode and small-object decode were mixed, and there are wide run-to-run outliers; don't treat the walker gain as a universal engine throughput improvement. The stand-alone walker scout reproduced the main gains independently: Loop 38.52→25.70 ms, AntennaPod 32.52→23.76 ms.

On four releases, only 26 of 954,320 observed ULEB/SLEB operations started outside the generic window; 70.27% of ULEB and 77.02% of SLEB fit one byte. Three cached integer variants, a fixed-width bypass and the split-span control were tested separately. The integer/fixed combination improved local decode medians but had mixed encode pricing, so it is archived with the stronger cached-string patch kept independent.

The string patch preserved 96 native wire/reconstruction receipts, 77 ordinary physical-read/slot traces across 11 DEXs, and 7,392 generated string boundary/cap/failure controls. The separate integer oracle matched 188,160 signed/unsigned cursor cases with full source read traces. [Method](METHOD.md) · [Reproduce](REPRODUCE.md)

Both the preferred string-only source and independent combined integer/fixed source passed focused managed root tests, fidelity race checks, standalone vet and the single-file executable build.
