# LR353: static dictionaries solve amplification, but scarcely add storage savings

Four authentic cohorts from MA678, sampled by SHA-256 of decoded bytes before training. Per-family training/held-out: Babel 23/52, Svelte 72/190, TypeBox 298/914, Vue 46/171. Every held-out record is verified against decoded native bytes, with 48 cells and 196,608 exact measured probes. Ext4 allocation pays real dictionary, data and exact full-identifier index files. Candidate and baseline independently authenticate payload bytes. No LR352 neighbor reconstruction is needed.

| Family | Native-frame pack | Same-level solo | Best preset | Preset versus solo |
|---|---:|---:|---:|---:|
| Babel | 61,440 | 57,344 | 61,440 | 4,096 worse |
| Svelte | 155,648 | 143,360 | 143,360 | unchanged |
| TypeBox | 675,840 | 614,400 | 606,208 | 8,192 better |
| Vue core | 585,728 | 540,672 | 540,672 | unchanged |

Only TypeBox clears the frozen >10% saving versus the native-frame baseline (10.3%), and almost all of that comes from per-entry recompression, not the dictionary. Its best candidates measured 0.75–0.91x bracketed CPU; Svelte/Vue stayed comparable or modestly slower. Small Babel timings show outliers. Pass/fail is settled by actual physical size, not timer noise. Do not add persistent dictionaries; this limited result does not reject more specialized FSST/field transforms or a different corpus. If a widely-used layout ships eventually, evaluate solo re-encode separately with actual Go compile/reader parity, not just Python zlib size.
