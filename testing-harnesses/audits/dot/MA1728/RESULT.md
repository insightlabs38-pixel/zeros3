# MA1728 | Block-table prefix holdout across actual codecs

Hold out healthy restartable DEFLATE packs at 4, 8, and 32 KiB blocks and native cold LZRC with a pack dictionary. Run 576 exact signed ranges against the stock-size read and two smaller first-read capacities from MA1727. Count returned local file bytes and second header reads separately. No lookup or layout changes.

| Encoding, 4 KiB range | Stock calls / bytes | 32 KiB-sized first read calls / bytes |
|---|---:|---:|
| DEFLATE 4 KiB | 78 / 140,684 | 105 / 140,684 |
| DEFLATE 8 KiB | 78 / 184,570 | 105 / 175,678 |
| DEFLATE 32 KiB | 74 / 429,602 | 74 / 415,094 |
| Cold LZRC | 78 / 512,565 | 78 / 496,941 |

The extra 27 calls come entirely from fetching the missing table suffix; at 64 KiB the small-block cases add 41 calls. For the larger blocks the narrow-byte benefit is 3–4%; no extra calls in these tested cases. Do not apply a general smaller limit: the narrow savings do not justify increasing file calls by 35% on valid small-block packs. A native-codec-specific hint is a possible future control, not an adoption recommendation. All measurements are file-boundary counts, not device traffic.
