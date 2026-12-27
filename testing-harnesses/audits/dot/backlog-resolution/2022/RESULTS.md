# Actual adjacent CLR native component-grouping reference

The native DF215 CLR producer and decoder ran on six independently acquired official NuGet packages, three adjacent releases per family. Four grouping modes used the existing hot pack staging compressor, verified physical pack records, and reconstructed every original DLL byte-for-byte. All eight family/mode subtests passed.

| Family | Stock bytes | Blind four | Sticky four | Sticky eight |
| --- | ---: | ---: | ---: | ---: |
| Newtonsoft.Json | 665389 | 698838 | 625198 | 610967 |
| System.Text.Json | 428965 | 485410 | 402719 | 390549 |

Sticky cumulative savings were 6–9%; blind grouping regressed both families. These are cumulative physical staged pack sizes, inclusive of the reference grouping directories, not a production format change. On the last release, sticky four/eight sum-of-isolated decoded bytes were 3.70/6.15x for Newtonsoft and 3.62/6.70x for System.Text.Json compared with ordinary component reads. Whole unique grouped logical bytes were 1.72/2.00x and 1.26/1.32x respectively on that last release. The newest individual pack was larger with sticky grouping in both families. Earlier releases and the exact source data are in panel.txt and catalog-receipts.json.

**Disposition:** conditional research reference; no native default or format change. Investigate actual blocked-record partial reads before deciding whether co-packing can retain cross-generation reuse without isolated-read amplification. The absolute extra grouping directory cost and historical pack retention must be included. Independent DEX holdout pending.
